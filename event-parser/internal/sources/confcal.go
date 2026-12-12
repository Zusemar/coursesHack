package sources

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Zusemar/coursesHack/event-parser/internal/domain"
)

const (
	confCalURL      = "https://confcal.rpa.icu/api/events"
	confCalPageSize = 100
	confCalMaxPages = 30 // Per filter. Fail closed if this ceiling is reached.
)

type ConfCal struct {
	endpoint string
	http     sourceHTTP
	moscow   *time.Location
}

func NewConfCal(moscow *time.Location) *ConfCal {
	return &ConfCal{
		endpoint: confCalURL,
		moscow:   moscow,
		http: sourceHTTP{
			client: &http.Client{
				Timeout: 10 * time.Second,
				// Reject redirects instead of following them outside this documented endpoint.
				CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
			},
			interval: time.Second,
		},
	}
}

func (*ConfCal) Name() string { return "confcal" }

type confCalLabel struct {
	Slug  string `json:"slug"`
	Title string `json:"title"`
}

type confCalEvent struct {
	ID          int64          `json:"id"`
	Title       string         `json:"title"`
	Description string         `json:"description"`
	URL         string         `json:"url"`
	AllDay      bool           `json:"all_day"`
	StartsAt    string         `json:"starts_at"`
	Format      string         `json:"format"`
	Lifecycle   string         `json:"lifecycle"`
	City        confCalLabel   `json:"city"`
	Venue       string         `json:"venue"`
	Tags        []string       `json:"tags"`
	Topics      []confCalLabel `json:"topics"`
	UpdatedAt   string         `json:"updated_at"`
}

type confCalPage struct {
	Items []confCalEvent `json:"items"`
	Count *int           `json:"count"`
	Total *int           `json:"total"`
}

func (c *ConfCal) Fetch(ctx context.Context, from, to time.Time) (Batch, error) {
	if !to.After(from) {
		return Batch{}, errors.New("invalid event window")
	}
	endpoint, err := url.Parse(c.endpoint)
	if err != nil {
		return Batch{}, err
	}
	batch := Batch{Events: []domain.Event{}, Skipped: make(map[string]int)}
	var records []confCalEvent
	byID := make(map[int64]int)
	filters := [][2]string{{"city", "moscow"}, {"format", "online"}, {"format", "hybrid"}}
	for _, filter := range filters {
		query := endpoint.Query()
		query.Set("date_from", from.In(c.moscow).Format(time.DateOnly))
		query.Set("date_to", to.Add(-time.Nanosecond).In(c.moscow).Format(time.DateOnly))
		query.Set("limit", strconv.Itoa(confCalPageSize))
		query.Set(filter[0], filter[1])
		err := c.pages(ctx, *endpoint, query, func(record confCalEvent) {
			if index, exists := byID[record.ID]; record.ID > 0 && exists {
				batch.Skipped["duplicate_id"]++
				if newerConfCalRecord(record, records[index]) {
					records[index] = record
				}
				return
			}
			if record.ID > 0 {
				byID[record.ID] = len(records)
			}
			records = append(records, record)
		})
		if err != nil {
			return Batch{}, fmt.Errorf("%s=%s: %w", filter[0], filter[1], err)
		}
	}
	duplicates := make(map[string]bool)
	for _, record := range records {
		event, reason := c.candidate(record, from, to)
		if reason != "" {
			batch.Skipped[reason]++
			continue
		}
		day := event.StartsAt.In(c.moscow).Format(time.DateOnly)
		link := domain.ExternalURLKey(event.URL) + "|" + day
		title := domain.DuplicateKey(event.Title, *event.StartsAt, c.moscow)
		if duplicates["url:"+link] || duplicates["title:"+title] {
			batch.Skipped["duplicate_event"]++
			continue
		}
		duplicates["url:"+link], duplicates["title:"+title] = true, true
		batch.Events = append(batch.Events, event)
	}
	return batch, nil
}

func newerConfCalRecord(a, b confCalEvent) bool {
	at, err := time.Parse(time.RFC3339, a.UpdatedAt)
	bt, _ := time.Parse(time.RFC3339, b.UpdatedAt)
	return err == nil && at.After(bt)
}

func (c *ConfCal) pages(ctx context.Context, endpoint url.URL, query url.Values, add func(confCalEvent)) error {
	offset := 0
	seen := make(map[int64]bool)
	for page := 0; page < confCalMaxPages; page++ {
		query.Set("offset", strconv.Itoa(offset))
		endpoint.RawQuery = query.Encode()
		body, err := c.http.get(ctx, endpoint.String())
		if err != nil {
			return fmt.Errorf("offset %d: %w", offset, err)
		}
		var response confCalPage
		if err := json.Unmarshal(body, &response); err != nil {
			return fmt.Errorf("offset %d: invalid JSON: %w", offset, err)
		}
		if response.Items == nil || response.Count == nil || response.Total == nil ||
			*response.Count != len(response.Items) || *response.Count > confCalPageSize ||
			*response.Total < offset+len(response.Items) {
			return fmt.Errorf("offset %d: inconsistent pagination", offset)
		}
		progress := false
		for _, record := range response.Items {
			progress = progress || record.ID <= 0 || !seen[record.ID]
			seen[record.ID] = true
			add(record)
		}
		if !progress && (len(response.Items) > 0 || offset < *response.Total) {
			return fmt.Errorf("offset %d: pagination made no progress", offset)
		}
		offset += len(response.Items)
		if offset == *response.Total {
			return nil
		}
	}
	return fmt.Errorf("pagination exceeded %d pages", confCalMaxPages)
}

var priorityTopics = []string{
	"backend", "frontend", "mobile", "devops", "data", "security", "qa", "gamedev", "ai", "hardware",
}

func (c *ConfCal) candidate(row confCalEvent, from, to time.Time) (domain.Event, string) {
	var raw domain.Event
	switch domain.NormalizeSearch(row.Lifecycle) {
	case "", "scheduled":
	default:
		return raw, "unsupported_lifecycle"
	}
	if row.Format != "online" && row.Format != "hybrid" && (row.Format != "offline" || row.City.Slug != "moscow") {
		return raw, "outside_geography"
	}

	title := domain.NormalizeSearch(row.Title)
	subject := title + " " + domain.NormalizeSearch(strings.Join(row.Tags, " "))
	description := domain.NormalizeSearch(row.Description)
	combined := subject + " " + description
	if hasPhrase(combined, "только для школьников", "для учащихся 8–11 классов", "регистрация закрыта",
		"регистрация завершена", "прием заявок завершен", "участие из россии недоступно") {
		return raw, "closed_or_ineligible"
	}
	// A school-only title is a stronger signal than a description listing both school and university students.
	if strings.Contains(title, "для школьников") && !strings.Contains(combined, "студент") {
		return raw, "closed_or_ineligible"
	}

	if hasPhrase(title, "прием заявок", "регистрация на ", "registration opens") {
		return raw, "registration_window_only"
	}
	ctf := strings.HasPrefix(subject, "ctf") || strings.Contains(subject, " ctf")
	hackathon := ctf || hasPhrase(subject, "хакатон", "hackathon")
	technical := hasPhrase(subject, "алгоритм", "программирован", "карьера в it", "карьера в ит",
		"software engineering", "системный анализ", "разработк", "инфраструктур", "кибер",
		"искусственный интеллект", " ai ", "машинное обуч", "модел", "нейросет", "анализ данных",
		"аналитик", "субд", "робототех", "печатных плат", "embedded", " ux", "ux/ui")
	if hasPhrase(title, "научная премия", "конкурс красоты", "тренд-репорт", "promediatech", "b2b pr+") {
		return raw, "outside_topics"
	}
	var tags []string
	var topic string
	for _, label := range row.Topics {
		if !slices.Contains(priorityTopics, label.Slug) {
			continue
		}
		if (label.Slug == "ai" || label.Slug == "data") && !technical {
			continue
		}
		if topic == "" {
			topic = label.Title
		}
		tags = append(tags, label.Slug)
	}
	if len(tags) == 0 && !hackathon && !technical {
		return raw, "outside_topics"
	}
	kind := DefaultKind
	if hackathon || hasPhrase(subject, "соревнован", "олимпиад", "челлендж", "challenge") {
		kind = "hackathon"
	}
	if ctf {
		tags = append(tags, "ctf")
	}
	start, err := time.Parse(time.RFC3339, row.StartsAt)
	if row.AllDay || err != nil || start.IsZero() {
		return raw, "missing_exact_start"
	}
	if start.Before(from) || !start.Before(to) {
		return raw, "outside_window"
	}

	// A date-only end_date is deliberately unused. ConfCal has no structured organizer,
	// registration deadline or exact end in the verified public listing.
	location := strings.TrimSpace(row.Venue)
	if city := strings.TrimSpace(row.City.Title); city != "" && !strings.Contains(location, city) {
		location = strings.Trim(strings.Join([]string{city, location}, ", "), ", ")
	}
	format := map[string]string{"online": "Онлайн", "hybrid": "Гибрид"}[row.Format]
	if format != "" {
		location = strings.Trim(strings.Join([]string{location, format}, ", "), ", ")
	}
	if row.ID <= 0 {
		return raw, "missing_id"
	}
	original, err := url.Parse(strings.TrimSpace(row.URL))
	if err != nil || original == nil || intermediary(original.Hostname()) {
		return raw, "unverified_url"
	}
	raw = domain.Event{
		ExternalID: strconv.FormatInt(row.ID, 10), Title: strings.TrimSpace(row.Title),
		URL: original.String(), Kind: kind, Description: row.Description, Location: location,
		Topic: topic, Tags: append(tags, row.Tags...), StartsAt: &start,
	}
	if reason := domain.ImportRejection(raw, from); reason != "" {
		return domain.Event{}, "invalid_import_fields"
	}
	return raw, ""
}

func hasPhrase(value string, phrases ...string) bool {
	return slices.ContainsFunc(phrases, func(phrase string) bool { return strings.Contains(value, phrase) })
}

func intermediary(host string) bool {
	host = strings.ToLower(strings.TrimSuffix(host, "."))
	for _, domain := range []string{"confcal.rpa.icu", "ict2go.ru", "freeitevent.ru", "hacklist.ru", "networkly.app", "ctftime.org", "t.me", "telegram.me"} {
		if host == domain || strings.HasSuffix(host, "."+domain) {
			return true
		}
	}
	return false
}
