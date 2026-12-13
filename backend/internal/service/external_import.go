package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// External import turns events from an allowed source into external catalog cards. Only internships may omit exact dates.

// RawEvent is one event as read from a source file, before validation.
type RawEvent struct {
	Observation       *Observation
	ObservationSource string
	ExternalID        string
	Title             string
	URL               string
	Kind              string // hackathon, meetup or internship; empty means the import default
	Description       string
	Organizer         string
	Location          string
	Topic             string
	Tags              []string
	StartsOn          string
	DeadlineOn        string
	StartsAt          *time.Time
	EndsAt            *time.Time
	Deadline          *time.Time
}

// ExternalEvent is a validated event ready to be stored as an external activity.
type ExternalEvent struct {
	SeenAt       time.Time
	VisibleUntil *time.Time
	DeadlineOn   string
	StartsOn     string
	Withdraw     string
	Reopen       bool
	Source       string
	ExternalID   string
	ActivityID   string
	Kind         string
	Title        string
	URL          string
	Description  string
	Organizer    string
	Location     *string
	Topic        *string
	Tags         []string
	StartsAt     *time.Time
	EndsAt       *time.Time
	Deadline     *time.Time
	Hash         string
}

type ImportOptions struct {
	ReopenID    string // single explicitly reviewed new intake
	Source      string
	DefaultKind string
	Publish     bool // false keeps new cards unpublished until reviewed
	Now         time.Time
}

type ImportOutcome string

const (
	ImportWithdrawn ImportOutcome = "withdrawn"
	ImportCreated   ImportOutcome = "created"
	ImportUpdated   ImportOutcome = "updated"
	ImportUnchanged ImportOutcome = "unchanged"
	ImportDuplicate ImportOutcome = "duplicate" // same title and start as another card
	ImportRejected  ImportOutcome = "rejected"
)

type ImportResult struct {
	ExternalID string
	ActivityID string
	Title      string
	Outcome    ImportOutcome
	Reason     string
}

var ErrInvalidImport = errors.New("invalid import")

type externalImportRepository interface {
	// SaveExternalEvent creates or updates the card for (source, external id) in one transaction.
	SaveExternalEvent(ctx context.Context, event ExternalEvent, publish bool, now time.Time) (ImportOutcome, error)
}

type ExternalImporter struct {
	repository externalImportRepository
}

func NewExternalImporter(repository externalImportRepository) *ExternalImporter {
	return &ExternalImporter{repository: repository}
}

var importKinds = []string{"hackathon", "meetup", "internship"}

// Import validates every event and stores the valid ones. Rejected events do not stop the import.
func (i *ExternalImporter) Import(ctx context.Context, events []RawEvent, options ImportOptions) ([]ImportResult, error) {
	source := strings.Join(strings.Fields(options.Source), " ")
	if source == "" || utf8.RuneCountInString(source) > 120 {
		return nil, fmt.Errorf("%w: source name is required, up to 120 characters", ErrInvalidImport)
	}
	if !slices.Contains(importKinds, options.DefaultKind) {
		return nil, fmt.Errorf("%w: kind must be hackathon, meetup or internship", ErrInvalidImport)
	}
	if options.ReopenID != "" && (!options.Publish || len(events) != 1 || events[0].ExternalID != options.ReopenID) {
		return nil, fmt.Errorf("%w: reopening requires -publish and a single matching ID", ErrInvalidImport)
	}
	results := make([]ImportResult, 0, len(events))
	seen := map[string]bool{}
	for _, raw := range events {
		event, err := NormalizeExternalEvent(raw, source, options.DefaultKind, options.Now)
		result := ImportResult{ExternalID: raw.ExternalID, Title: strings.TrimSpace(raw.Title)}
		if err != nil {
			result.Outcome, result.Reason = ImportRejected, err.Error()
			results = append(results, result)
			continue
		}
		result.ExternalID, result.ActivityID = event.ExternalID, event.ActivityID
		if seen[event.ExternalID] {
			result.Outcome, result.Reason = ImportRejected, "повтор ID в файле"
			results = append(results, result)
			continue
		}
		seen[event.ExternalID] = true
		if options.ReopenID != "" {
			dated := event.Deadline != nil || event.DeadlineOn != "" || event.StartsAt != nil || event.StartsOn != ""
			if event.SeenAt.IsZero() || event.Withdraw != "" || !dated {
				return nil, fmt.Errorf("%w: reopening requires an observed, dated internship", ErrInvalidImport)
			}
			event.Reopen = true
		}
		outcome, err := i.repository.SaveExternalEvent(ctx, event, options.Publish, options.Now)
		if err != nil {
			return results, err
		}
		result.Outcome = outcome
		if outcome == ImportRejected {
			result.Reason = "устаревшее наблюдение или блокировка публикации"
		}
		results = append(results, result)
	}
	return results, nil
}

// NormalizeExternalEvent trims and validates one event. The activity ID is derived from the source
// and the external ID, so a repeated import maps to the same card.
func NormalizeExternalEvent(raw RawEvent, source, defaultKind string, now time.Time) (ExternalEvent, error) {
	clean := func(s string, limit int) string {
		s = strings.Join(strings.Fields(s), " ")
		if utf8.RuneCountInString(s) > limit {
			s = string([]rune(s)[:limit-1]) + "…"
		}
		return s
	}
	event := ExternalEvent{
		Source: source, ExternalID: strings.TrimSpace(raw.ExternalID), Title: clean(raw.Title, 200),
		URL: strings.TrimSpace(raw.URL), Organizer: clean(raw.Organizer, 120), Kind: strings.TrimSpace(raw.Kind),
		StartsAt: utcPtr(raw.StartsAt), EndsAt: utcPtr(raw.EndsAt), Deadline: utcPtr(raw.Deadline),
	}
	// Descriptions keep paragraphs.
	lines := strings.Split(strings.ReplaceAll(raw.Description, "\r\n", "\n"), "\n")
	for i, line := range lines {
		lines[i] = strings.Join(strings.Fields(line), " ")
	}
	event.Description = strings.TrimSpace(strings.Join(lines, "\n"))
	if utf8.RuneCountInString(event.Description) > 4000 {
		event.Description = string([]rune(event.Description)[:3999]) + "…"
	}
	if event.ExternalID == "" || utf8.RuneCountInString(event.ExternalID) > 500 {
		return ExternalEvent{}, errors.New("нет ID события в источнике")
	}
	if event.Kind == "" {
		event.Kind = defaultKind
	}
	if !slices.Contains(importKinds, event.Kind) {
		return ExternalEvent{}, fmt.Errorf("неизвестный формат %q", event.Kind)
	}
	id := sha256.Sum256([]byte(source + "\x00" + event.ExternalID))
	event.ActivityID = "ext-" + hex.EncodeToString(id[:6])

	if raw.StartsOn != "" || raw.DeadlineOn != "" {
		if event.Kind != "hackathon" || raw.StartsOn != "" && event.StartsAt != nil || raw.DeadlineOn != "" && event.Deadline != nil {
			return ExternalEvent{}, errors.New("несовместимые тип или точность даты хакатона")
		}
		zone, err := time.LoadLocation("Europe/Moscow")
		if err != nil {
			return ExternalEvent{}, err
		}
		for _, day := range []string{raw.StartsOn, raw.DeadlineOn} {
			if day == "" {
				continue
			}
			if _, err := time.Parse(time.DateOnly, day); err != nil || day < now.In(zone).Format(time.DateOnly) {
				return ExternalEvent{}, errors.New("некорректная или прошедшая дата хакатона")
			}
		}
		event.StartsOn, event.DeadlineOn = raw.StartsOn, raw.DeadlineOn
	}
	if err := event.applyObservation(raw, now); err != nil {
		return ExternalEvent{}, err
	}
	if event.Withdraw != "" {
		return event, nil
	}
	switch {
	case event.Title == "":
		return ExternalEvent{}, errors.New("нет названия")
	case !validHTTPS(event.URL):
		return ExternalEvent{}, errors.New("нет HTTPS-ссылки на оригинал")
	case event.Kind != "internship" && event.StartsAt == nil && event.Deadline == nil && event.StartsOn == "" && event.DeadlineOn == "":
		return ExternalEvent{}, errors.New("нет даты начала и дедлайна")
	}
	if event.StartsAt != nil {
		if event.EndsAt == nil || !event.EndsAt.After(*event.StartsAt) {
			// The source did not say when it ends. Store a minimal valid session, not a guess:
			// the card shows the start time only.
			end := event.StartsAt.Add(time.Hour)
			event.EndsAt = &end
		}
		if !event.EndsAt.After(now) && (event.Deadline == nil || !event.Deadline.After(now)) {
			return ExternalEvent{}, errors.New("событие уже прошло")
		}
	} else if event.Deadline != nil && !event.Deadline.After(now) {
		return ExternalEvent{}, errors.New("дедлайн уже прошёл")
	}
	if event.Organizer == "" {
		event.Organizer = source
	}
	if location := clean(raw.Location, 200); location != "" {
		event.Location = &location
	}
	if topic := clean(raw.Topic, 60); topic != "" {
		event.Topic = &topic
	}
	for _, tag := range raw.Tags {
		if tag = strings.ToLower(clean(tag, 40)); tag != "" && !slices.Contains(event.Tags, tag) && len(event.Tags) < 10 {
			event.Tags = append(event.Tags, tag)
		}
	}
	if event.Tags == nil {
		event.Tags = []string{}
	}

	content := sha256.New()
	for _, part := range []string{event.Kind, event.Title, event.URL, event.Description, event.Organizer, value(event.Location),
		value(event.Topic), strings.Join(event.Tags, ","), timeKey(event.StartsAt), timeKey(event.EndsAt), timeKey(event.Deadline)} {
		content.Write([]byte(part + "\x00"))
	}
	if event.DeadlineOn != "" || event.StartsOn != "" {
		content.Write([]byte(event.DeadlineOn + "\x00" + event.StartsOn))
	}
	event.Hash = hex.EncodeToString(content.Sum(nil))
	return event, nil
}

// DuplicateKey identifies the same event published by two sources: normalized title and Moscow date.
func DuplicateKey(title string, at time.Time, location *time.Location) string {
	return NormalizeSearch(strings.Join(strings.Fields(title), " ")) + "|" + at.In(location).Format(time.DateOnly)
}

func validHTTPS(raw string) bool {
	parsed, err := url.Parse(raw)
	return err == nil && parsed.Scheme == "https" && parsed.Host != "" && parsed.User == nil && len(raw) <= 2000
}

func utcPtr(t *time.Time) *time.Time {
	if t == nil || t.IsZero() {
		return nil
	}
	u := t.UTC().Truncate(time.Second)
	return &u
}

func timeKey(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format(time.RFC3339)
}
