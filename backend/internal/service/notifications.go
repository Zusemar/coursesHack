package service

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log"
	"slices"
	"strings"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
)

// Notification kinds. A deadline message is worded differently from a start reminder.
const (
	NotifyReminder    = "reminder"
	NotifyChange      = "change"
	NotifyDeadline    = "deadline"
	NotifyNewActivity = "new_activity"
)

const (
	ReminderLead       = 24 * time.Hour
	DeadlineLead       = 48 * time.Hour
	NewActivityWindow  = 7 * 24 * time.Hour
	NewActivitiesLimit = 3
	MaxDeliveryTries   = 3
	DeliveryRetryDelay = 5 * time.Minute
	deliveryBatch      = 50
)

var (
	ErrNotificationsUnavailable = errors.New("notification store unavailable")
	// ErrRecipientUnavailable means that Telegram will not deliver to this chat: the user has not
	// started the bot, blocked it or the chat does not exist. Retrying does not help.
	ErrRecipientUnavailable = errors.New("telegram recipient unavailable")
)

// Notification is a planned message. Key is unique per user and makes planning idempotent.
type Notification struct {
	UserID     int64
	Kind       string
	Key        string
	ActivityID string
	Text       string
	ButtonURL  string
	ExpiresAt  time.Time
}

// SessionSnapshot is the schedule of a session that the user already knows.
type SessionSnapshot struct {
	SessionID string
	StartsAt  time.Time
	Building  *string
	Room      *string
}

// NotificationUser is one subscribed user with the data needed for planning, read in one snapshot.
type NotificationUser struct {
	ID         int64
	EnabledAt  time.Time
	Activities []ActivityRecord
	Interests  []string
	Hidden     []string
	Snapshots  map[string]SessionSnapshot
	Published  map[string]time.Time // activities published after EnabledAt, within NewActivityWindow
}

type Delivery struct {
	ID        int64
	UserID    int64
	Text      string
	ButtonURL string
	Attempts  int
	ExpiresAt time.Time
	Enabled   bool
}

type NotificationSettings struct {
	Enabled   bool
	Available bool
	Recent    []DeliveryRecord
}

type DeliveryRecord struct {
	Kind      string
	Text      string
	Status    string
	CreatedAt time.Time
	SentAt    *time.Time
}

type notificationRepository interface {
	LoadNotificationUsers(ctx context.Context, now time.Time) ([]NotificationUser, error)
	EnqueueNotifications(ctx context.Context, userID int64, notifications []Notification, snapshots []SessionSnapshot) error
	ClaimDeliveries(ctx context.Context, now time.Time, limit int, retryAt time.Time) ([]Delivery, error)
	FinishDelivery(ctx context.Context, id int64, status, lastError string, now time.Time) error
	DisableNotifications(ctx context.Context, userID int64) error
}

// Sender delivers one message to a private Telegram chat. A nil button URL means no button.
type Sender interface {
	Send(ctx context.Context, chatID int64, text, buttonURL string) error
}

type Notifier struct {
	repository notificationRepository
	sender     Sender
	location   *time.Location
	appURL     string
	now        func() time.Time
}

func NewNotifier(repository notificationRepository, sender Sender, location *time.Location, appURL string) *Notifier {
	return &Notifier{repository: repository, sender: sender, location: location, appURL: appURL, now: time.Now}
}

// Plan stores new messages for all subscribed users and returns them.
func (n *Notifier) Plan(ctx context.Context) ([]Notification, error) {
	now := n.now()
	users, err := n.repository.LoadNotificationUsers(ctx, now)
	if err != nil {
		return nil, err
	}
	var planned []Notification
	for _, user := range users {
		notifications, snapshots := PlanNotifications(user, now, n.location, n.appURL)
		if len(notifications) == 0 && len(snapshots) == 0 {
			continue
		}
		if err := n.repository.EnqueueNotifications(ctx, user.ID, notifications, snapshots); err != nil {
			return planned, err
		}
		planned = append(planned, notifications...)
	}
	return planned, nil
}

// Preview plans messages without storing them or touching snapshots.
func (n *Notifier) Preview(ctx context.Context) ([]Notification, error) {
	now := n.now()
	users, err := n.repository.LoadNotificationUsers(ctx, now)
	if err != nil {
		return nil, err
	}
	var planned []Notification
	for _, user := range users {
		notifications, _ := PlanNotifications(user, now, n.location, n.appURL)
		planned = append(planned, notifications...)
	}
	return planned, nil
}

// Deliver sends due messages. A claimed row is leased until retryAt, so parallel workers do not
// send it twice. A crash after sending and before saving the result can repeat one message.
func (n *Notifier) Deliver(ctx context.Context) (sent int, err error) {
	now := n.now()
	deliveries, err := n.repository.ClaimDeliveries(ctx, now, deliveryBatch, now.Add(DeliveryRetryDelay))
	if err != nil {
		return 0, err
	}
	for _, d := range deliveries {
		status, lastError := "sent", ""
		switch {
		case !d.Enabled:
			status, lastError = "skipped", "notifications disabled"
		case !now.Before(d.ExpiresAt):
			status, lastError = "skipped", "expired"
		default:
			sendErr := n.sender.Send(ctx, d.UserID, d.Text, d.ButtonURL)
			switch {
			case sendErr == nil:
				sent++
			case errors.Is(sendErr, ErrRecipientUnavailable):
				status, lastError = "failed", sendErr.Error()
				if err := n.repository.DisableNotifications(ctx, d.UserID); err != nil {
					return sent, err
				}
			case d.Attempts >= MaxDeliveryTries:
				status, lastError = "failed", sendErr.Error()
			default:
				status, lastError = "pending", sendErr.Error()
			}
		}
		if err := n.repository.FinishDelivery(ctx, d.ID, status, lastError, n.now()); err != nil {
			return sent, err
		}
	}
	return sent, nil
}

// Run plans and delivers until ctx is cancelled. Errors are logged and retried on the next tick.
func (n *Notifier) Run(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		if _, err := n.Plan(ctx); err != nil && ctx.Err() == nil {
			log.Printf("notifications: plan: %v", err)
		}
		if _, err := n.Deliver(ctx); err != nil && ctx.Err() == nil {
			log.Printf("notifications: deliver: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// PlanNotifications decides which messages a user should get now and which session snapshots to
// store. It only reads the user's own registrations, plans, interests and hidden cards.
func PlanNotifications(user NotificationUser, now time.Time, location *time.Location, appURL string) ([]Notification, []SessionSnapshot) {
	var result []Notification
	var snapshots []SessionSnapshot
	add := func(kind, key string, a Activity, text string, expires time.Time) {
		result = append(result, Notification{
			UserID: user.ID, Kind: kind, Key: key, ActivityID: a.ID, Text: text,
			ButtonURL: activityLink(appURL, a.ID), ExpiresAt: expires,
		})
	}
	hidden := make(map[string]bool, len(user.Hidden))
	for _, id := range user.Hidden {
		hidden[id] = true
	}

	type candidate struct {
		activity  Activity
		published time.Time
		expires   time.Time
		when      string
	}
	var fresh []candidate
	for _, record := range prepareFeedActivities(user.Activities, now) {
		a := record.Activity
		registered := a.Viewer.Registration != nil
		saved := a.Viewer.Saved
		if registered || saved {
			for _, s := range record.Sessions {
				if !s.EndsAt.After(now) {
					continue
				}
				current := SessionSnapshot{SessionID: s.ID, StartsAt: s.StartsAt, Building: s.Building, Room: s.Room}
				known, ok := user.Snapshots[s.ID]
				switch {
				case !ok:
					snapshots = append(snapshots, current)
				case !sameSchedule(known, current):
					snapshots = append(snapshots, current)
					if s.StartsAt.After(now) {
						key := fmt.Sprintf("change:%s:%d:%s:%s", s.ID, s.StartsAt.Unix(), value(s.Building), value(s.Room))
						add(NotifyChange, key, a, changeText(a.Title, known, current, location), s.StartsAt)
					}
				}
				if s.StartsAt.After(now) && !s.StartsAt.After(now.Add(ReminderLead)) {
					status := "Ты в списке участников."
					if !registered {
						status = "Это есть в твоих планах."
					}
					text := fmt.Sprintf("Напоминание: «%s»\nНачало: %s%s\n%s", a.Title, formatMoment(s.StartsAt, location), placeSuffix(s.Building, s.Room), status)
					add(NotifyReminder, "reminder:"+s.ID, a, text, s.StartsAt)
				}
			}
			if saved && !registered && a.Deadline != nil && a.Deadline.After(now) && !a.Deadline.After(now.Add(DeadlineLead)) {
				text := fmt.Sprintf("Дедлайн подачи заявок: «%s»\nЗаявки принимаются до %s. Это срок подачи, а не время начала.", a.Title, formatMoment(*a.Deadline, location))
				add(NotifyDeadline, fmt.Sprintf("deadline:%s:%d", a.ID, a.Deadline.Unix()), a, text, *a.Deadline)
			}
			continue
		}

		published, ok := user.Published[a.ID]
		if !ok || hidden[a.ID] || !record.VisibleInList(now) || !matchesInterests(a, user.Interests) {
			continue
		}
		c := candidate{activity: a, published: published, expires: now.Add(NewActivityWindow)}
		switch {
		case a.Session != nil && a.Session.StartsAt.After(now):
			c.expires, c.when = a.Session.StartsAt, "Начало: "+formatMoment(a.Session.StartsAt, location)
		case a.Deadline != nil:
			c.expires, c.when = *a.Deadline, "Заявки до "+formatMoment(*a.Deadline, location)
		default:
			continue
		}
		fresh = append(fresh, c)
	}
	slices.SortFunc(fresh, func(a, b candidate) int {
		if order := b.published.Compare(a.published); order != 0 {
			return order
		}
		return cmp.Compare(a.activity.ID, b.activity.ID)
	})
	for _, c := range fresh[:min(len(fresh), NewActivitiesLimit)] {
		text := fmt.Sprintf("Новое по твоим интересам: «%s»\n%s", c.activity.Title, c.when)
		if c.activity.External {
			text += "\nОрганизатор: " + c.activity.Organizer + ". Участие оформляется у организатора."
		}
		add(NotifyNewActivity, "new:"+c.activity.ID, c.activity, text, c.expires)
	}
	return result, snapshots
}

func matchesInterests(a Activity, interests []string) bool {
	tags := ActivityTags(a.Activity)
	for _, interest := range interests {
		if _, ok := tags[strings.TrimSpace(NormalizeSearch(interest))]; ok {
			return true
		}
	}
	return false
}

func sameSchedule(a, b SessionSnapshot) bool {
	return a.StartsAt.Equal(b.StartsAt) && value(a.Building) == value(b.Building) && value(a.Room) == value(b.Room)
}

func changeText(title string, before, after SessionSnapshot, location *time.Location) string {
	var lines []string
	if !before.StartsAt.Equal(after.StartsAt) {
		lines = append(lines, fmt.Sprintf("Время: %s (было %s)", formatMoment(after.StartsAt, location), formatMoment(before.StartsAt, location)))
	} else {
		lines = append(lines, "Время прежнее: "+formatMoment(after.StartsAt, location))
	}
	if value(before.Building) != value(after.Building) || value(before.Room) != value(after.Room) {
		place := strings.TrimPrefix(placeSuffix(after.Building, after.Room), ", ")
		if place == "" {
			place = "уточняется"
		}
		old := strings.TrimPrefix(placeSuffix(before.Building, before.Room), ", ")
		if old == "" {
			old = "не указано"
		}
		lines = append(lines, fmt.Sprintf("Место: %s (было %s)", place, old))
	}
	return fmt.Sprintf("Изменение в расписании: «%s»\n%s", title, strings.Join(lines, "\n"))
}

func placeSuffix(building, room *string) string {
	parts := []string{}
	if b := strings.TrimSpace(value(building)); b != "" {
		parts = append(parts, b)
	}
	if r := strings.TrimSpace(value(room)); r != "" {
		parts = append(parts, "ауд. "+r)
	}
	if len(parts) == 0 {
		return ""
	}
	return ", " + strings.Join(parts, ", ")
}

var genitiveMonths = [...]string{"января", "февраля", "марта", "апреля", "мая", "июня", "июля", "августа", "сентября", "октября", "ноября", "декабря"}

// formatMoment writes Moscow time, e.g. "14 декабря, 18:30 (МСК)".
func formatMoment(t time.Time, location *time.Location) string {
	local := t.In(location)
	return fmt.Sprintf("%d %s, %02d:%02d (МСК)", local.Day(), genitiveMonths[local.Month()-1], local.Hour(), local.Minute())
}

func activityLink(appURL, id string) string {
	if appURL == "" {
		return ""
	}
	return appURL + "?startapp=activity_" + id
}

type notificationSettingsRepository interface {
	NotificationSettings(ctx context.Context, userID int64, recent int) (enabled bool, deliveries []DeliveryRecord, err error)
	SetNotificationsEnabled(ctx context.Context, user domain.Identity, enabled bool, now time.Time) error
}

// NotificationPreferences reads and changes the user's opt-in. Available reports whether the server
// can send messages at all (bot token and worker are configured).
type NotificationPreferences struct {
	repository notificationSettingsRepository
	available  bool
}

const recentDeliveries = 10

func NewNotificationPreferences(repository notificationSettingsRepository, available bool) *NotificationPreferences {
	return &NotificationPreferences{repository: repository, available: available}
}

func (p *NotificationPreferences) Settings(ctx context.Context, userID int64) (NotificationSettings, error) {
	enabled, recent, err := p.repository.NotificationSettings(ctx, userID, recentDeliveries)
	if err != nil {
		return NotificationSettings{}, err
	}
	if recent == nil {
		recent = []DeliveryRecord{}
	}
	return NotificationSettings{Enabled: enabled, Available: p.available, Recent: recent}, nil
}

func (p *NotificationPreferences) SetEnabled(ctx context.Context, user domain.Identity, enabled bool) (NotificationSettings, error) {
	if err := p.repository.SetNotificationsEnabled(ctx, user, enabled, time.Now()); err != nil {
		return NotificationSettings{}, err
	}
	return p.Settings(ctx, user.ID)
}
