package service

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
)

func notificationRecord(id, kind string, published bool, sessions ...domain.Session) ActivityRecord {
	topic := "Go"
	return ActivityRecord{
		Activity: domain.Activity{ID: id, Kind: kind, Title: "Карточка " + id, Organizer: "ITAM", Topic: &topic},
		Sessions: sessions,
	}
}

func strptr(s string) *string { return &s }

func TestPlanNotifications(t *testing.T) {
	moscow, err := time.LoadLocation("Europe/Moscow")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, time.December, 12, 12, 0, 0, 0, moscow)
	session := func(id string, startsIn time.Duration, room string) domain.Session {
		return domain.Session{ID: id, StartsAt: now.Add(startsIn), EndsAt: now.Add(startsIn + time.Hour), Building: strptr("Б-1"), Room: strptr(room)}
	}
	registered := &domain.ActivityRegistration{ID: "r", Status: domain.RegistrationConfirmed}

	soon := notificationRecord("soon", "meetup", true, session("soon-1", 3*time.Hour, "101"))
	soon.Activity.Viewer.Registration = registered
	later := notificationRecord("later", "meetup", true, session("later-1", 3*24*time.Hour, "202"))
	later.Activity.Viewer.Saved = true
	moved := notificationRecord("moved", "course", true, session("moved-1", 30*time.Hour, "305"))
	moved.Activity.Viewer.Registration = registered
	deadline := now.Add(20 * time.Hour)
	hack := notificationRecord("hack", "hackathon", true)
	hack.Activity.Viewer.Saved = true
	hack.Activity.Deadline = &deadline
	past := notificationRecord("past", "meetup", true, session("past-1", -3*time.Hour, "1"))
	past.Activity.Viewer.Registration = registered

	fresh := []ActivityRecord{}
	for i, id := range []string{"new-a", "new-b", "new-c", "new-d"} {
		r := notificationRecord(id, "meetup", true, session(id+"-1", time.Duration(48+i)*time.Hour, "1"))
		fresh = append(fresh, r)
	}
	design := notificationRecord("design", "meetup", true, session("design-1", 50*time.Hour, "1"))
	design.Activity.Topic = strptr("Дизайн")
	hiddenCard := notificationRecord("hidden-card", "meetup", true, session("hidden-1", 50*time.Hour, "1"))
	oldCard := notificationRecord("old-card", "meetup", true, session("old-1", 50*time.Hour, "1"))

	user := NotificationUser{
		ID: 7, EnabledAt: now.Add(-24 * time.Hour),
		Activities: append([]ActivityRecord{soon, later, moved, hack, past, design, hiddenCard, oldCard}, fresh...),
		Interests:  []string{"go"},
		Hidden:     []string{"hidden-card"},
		Snapshots: map[string]SessionSnapshot{
			"soon-1":  {SessionID: "soon-1", StartsAt: now.Add(3 * time.Hour), Building: strptr("Б-1"), Room: strptr("101")},
			"moved-1": {SessionID: "moved-1", StartsAt: now.Add(28 * time.Hour), Building: strptr("Б-1"), Room: strptr("300")},
		},
		Published: map[string]time.Time{
			"new-a": now.Add(-4 * time.Hour), "new-b": now.Add(-3 * time.Hour), "new-c": now.Add(-2 * time.Hour),
			"new-d": now.Add(-1 * time.Hour), "design": now.Add(-time.Hour), "hidden-card": now.Add(-time.Hour),
		},
	}

	got, snapshots := PlanNotifications(user, now, moscow, "https://t.me/bot/app")
	byKey := map[string]Notification{}
	for _, n := range got {
		if n.UserID != 7 {
			t.Fatalf("foreign user in %+v", n)
		}
		byKey[n.Key] = n
	}

	reminder, ok := byKey["reminder:soon-1"]
	if !ok || reminder.Kind != NotifyReminder || !strings.Contains(reminder.Text, "12 декабря, 15:00 (МСК), Б-1, ауд. 101") ||
		!strings.Contains(reminder.Text, "Ты в списке участников") || !reminder.ExpiresAt.Equal(now.Add(3*time.Hour)) ||
		reminder.ButtonURL != "https://t.me/bot/app?startapp=activity_soon" {
		t.Fatalf("reminder: %+v", reminder)
	}
	if _, ok := byKey["reminder:later-1"]; ok {
		t.Fatal("a session in three days is too early for a reminder")
	}
	change, ok := byKey["change:moved-1:"+strconv.FormatInt(now.Add(30*time.Hour).Unix(), 10)+":Б-1:305"]
	if !ok || change.Kind != NotifyChange || !strings.Contains(change.Text, "Время: 13 декабря, 18:00 (МСК) (было 13 декабря, 16:00 (МСК))") ||
		!strings.Contains(change.Text, "Место: Б-1, ауд. 305 (было Б-1, ауд. 300)") {
		t.Fatalf("change: %+v in %v", change, keys(byKey))
	}
	dl, ok := byKey["deadline:hack:"+strconv.FormatInt(deadline.Unix(), 10)]
	if !ok || dl.Kind != NotifyDeadline || !strings.Contains(dl.Text, "Заявки принимаются до 13 декабря, 08:00 (МСК)") ||
		!strings.Contains(dl.Text, "не время начала") {
		t.Fatalf("deadline: %+v", dl)
	}
	var fresher []string
	for _, n := range got {
		if n.Kind == NotifyNewActivity {
			fresher = append(fresher, n.ActivityID)
		}
	}
	if strings.Join(fresher, ",") != "new-d,new-c,new-b" {
		t.Fatalf("new activities must be the latest three matching interests, got %v", fresher)
	}
	if len(got) != 6 {
		t.Fatalf("unexpected messages: %v", keys(byKey))
	}

	// Baselines for unknown future sessions and the changed one; nothing for past or foreign sessions.
	stored := map[string]bool{}
	for _, s := range snapshots {
		stored[s.SessionID] = true
	}
	if len(snapshots) != 2 || !stored["later-1"] || !stored["moved-1"] {
		t.Fatalf("snapshots: %+v", snapshots)
	}

	// The same input with stored snapshots produces the same keys, so the unique index drops repeats.
	user.Snapshots["moved-1"] = snapshots[1]
	user.Snapshots["later-1"] = snapshots[0]
	again, more := PlanNotifications(user, now, moscow, "")
	if len(more) != 0 {
		t.Fatalf("no new snapshots expected, got %+v", more)
	}
	for _, n := range again {
		if n.Kind == NotifyChange || n.ButtonURL != "" {
			t.Fatalf("repeat planning: %+v", n)
		}
	}
}

func keys(m map[string]Notification) []string {
	out := []string{}
	for k := range m {
		out = append(out, k)
	}
	return out
}

type fakeNotificationRepo struct {
	deliveries []Delivery
	finished   map[int64]string
	disabled   []int64
}

func (f *fakeNotificationRepo) LoadNotificationUsers(context.Context, time.Time) ([]NotificationUser, error) {
	return nil, nil
}
func (f *fakeNotificationRepo) EnqueueNotifications(context.Context, int64, []Notification, []SessionSnapshot) error {
	return nil
}
func (f *fakeNotificationRepo) ClaimDeliveries(context.Context, time.Time, int, time.Time) ([]Delivery, error) {
	return f.deliveries, nil
}
func (f *fakeNotificationRepo) FinishDelivery(_ context.Context, id int64, status, _ string, _ time.Time) error {
	f.finished[id] = status
	return nil
}
func (f *fakeNotificationRepo) DisableNotifications(_ context.Context, userID int64) error {
	f.disabled = append(f.disabled, userID)
	return nil
}

type fakeSender map[int64]error

func (f fakeSender) Send(_ context.Context, chatID int64, _, _ string) error { return f[chatID] }

func TestDeliver(t *testing.T) {
	now := time.Date(2026, time.December, 12, 12, 0, 0, 0, time.UTC)
	later := now.Add(time.Hour)
	repo := &fakeNotificationRepo{finished: map[int64]string{}, deliveries: []Delivery{
		{ID: 1, UserID: 1, Attempts: 1, ExpiresAt: later, Enabled: true},
		{ID: 2, UserID: 2, Attempts: 1, ExpiresAt: later, Enabled: true},
		{ID: 3, UserID: 3, Attempts: 1, ExpiresAt: later, Enabled: true},
		{ID: 4, UserID: 3, Attempts: MaxDeliveryTries, ExpiresAt: later, Enabled: true},
		{ID: 5, UserID: 1, Attempts: 1, ExpiresAt: now, Enabled: true},
		{ID: 6, UserID: 1, Attempts: 1, ExpiresAt: later, Enabled: false},
	}}
	sender := fakeSender{2: ErrRecipientUnavailable, 3: errors.New("telegram: 429 Too Many Requests")}
	notifier := NewNotifier(repo, sender, time.UTC, "")
	notifier.now = func() time.Time { return now }
	sent, err := notifier.Deliver(context.Background())
	if err != nil || sent != 1 {
		t.Fatalf("sent %d, %v", sent, err)
	}
	want := map[int64]string{1: "sent", 2: "failed", 3: "pending", 4: "failed", 5: "skipped", 6: "skipped"}
	for id, status := range want {
		if repo.finished[id] != status {
			t.Errorf("delivery %d: %q, want %q", id, repo.finished[id], status)
		}
	}
	if len(repo.disabled) != 1 || repo.disabled[0] != 2 {
		t.Fatalf("blocked recipient must be unsubscribed: %v", repo.disabled)
	}
}
