package domain

import (
	"net/url"
	"strings"
	"time"
	"unicode/utf8"
)

// Event is the JSON contract of the team's import-events command.
type Event struct {
	ExternalID  string     `json:"id"`
	Title       string     `json:"title"`
	URL         string     `json:"url"`
	Kind        string     `json:"kind"`
	Description string     `json:"description,omitempty"`
	Organizer   string     `json:"organizer,omitempty"`
	Location    string     `json:"location,omitempty"`
	Topic       string     `json:"topic,omitempty"`
	Tags        []string   `json:"tags,omitempty"`
	StartsOn    string     `json:"startsOn,omitempty"`
	DeadlineOn  string     `json:"deadlineOn,omitempty"`
	StartsAt    *time.Time `json:"startsAt,omitempty"`
	EndsAt      *time.Time `json:"endsAt,omitempty"`
	Deadline    *time.Time `json:"deadline,omitempty"`
}

// WithoutZeroDates leaves missing event dates out of both JSON exports.
func (event Event) WithoutZeroDates() Event {
	event.StartsAt = nonZeroTime(event.StartsAt)
	event.EndsAt = nonZeroTime(event.EndsAt)
	event.Deadline = nonZeroTime(event.Deadline)
	return event
}

func nonZeroTime(value *time.Time) *time.Time {
	if value == nil || value.IsZero() {
		return nil
	}
	return value
}

// Internship preserves vacancy metadata without requiring an event date.
type Internship struct {
	Event
	Source      string     `json:"source"`
	Aggregator  string     `json:"aggregatorUrl"`
	EmployerURL string     `json:"employerUrl,omitempty"`
	Grade       string     `json:"grade"`
	WorkFormat  string     `json:"workFormat,omitempty"`
	Salary      string     `json:"salary,omitempty"`
	PublishedAt *time.Time `json:"publishedAt,omitempty"`
	UpdatedAt   *time.Time `json:"updatedAt,omitempty"`
	StartsOn    string     `json:"startsOn,omitempty"`
	DeadlineOn  string     `json:"deadlineOn,omitempty"`
	Status      string     `json:"status"`
}

// ImportRejection checks export eligibility for the planned team import contract.
func ImportRejection(event Event, now time.Time) string {
	switch {
	case strings.TrimSpace(event.ExternalID) == "" || utf8.RuneCountInString(strings.TrimSpace(event.ExternalID)) > 500:
		return "invalid_id"
	case strings.TrimSpace(event.Title) == "":
		return "missing_title"
	case !ValidHTTPS(event.URL):
		return "missing_original_https_url"
	case event.Kind != "meetup" && event.Kind != "hackathon" && event.Kind != "internship":
		return "unsupported_kind"
	}
	hasStart := event.StartsAt != nil && !event.StartsAt.IsZero()
	hasDeadline := event.Deadline != nil && !event.Deadline.IsZero()
	if event.Kind == "internship" && hasDeadline && !event.Deadline.After(now) {
		return "past_deadline"
	}
	if event.Kind == "hackathon" && !hasStart && !hasDeadline && (event.StartsOn != "" || event.DeadlineOn != "") {
		return ""
	}
	if !hasStart {
		if !hasDeadline {
			if event.Kind != "internship" {
				return "missing_start_and_deadline"
			}
			if event.EndsAt != nil && !event.EndsAt.IsZero() && !event.EndsAt.After(now) {
				return "past_event"
			}
			return ""
		}
		if !event.Deadline.After(now) {
			return "past_deadline"
		}
		return ""
	}
	end := event.StartsAt.Add(time.Hour)
	if event.EndsAt != nil && event.EndsAt.After(*event.StartsAt) {
		end = *event.EndsAt
	}
	if !end.After(now) && !(hasDeadline && event.Deadline.After(now)) {
		return "past_event"
	}
	return ""
}

func ValidHTTPS(raw string) bool {
	raw = strings.TrimSpace(raw)
	parsed, err := url.Parse(raw)
	return err == nil && parsed.Scheme == "https" && parsed.Hostname() != "" && parsed.User == nil && len(raw) <= 2000
}

func NormalizeSearch(value string) string {
	return strings.ReplaceAll(strings.ToLower(value), "ё", "е")
}

func DuplicateKey(title string, at time.Time, location *time.Location) string {
	return NormalizeSearch(strings.Join(strings.Fields(title), " ")) + "|" + at.In(location).Format(time.DateOnly)
}

// ExternalURLKey discards tracking parameters without changing the exported link.
func ExternalURLKey(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" {
		return ""
	}
	u.Host = strings.ToLower(u.Host)
	if !strings.HasPrefix(u.Fragment, "/") && !strings.HasPrefix(u.Fragment, "!/") {
		u.Fragment, u.RawFragment = "", ""
	}
	if u.Path == "" {
		u.Path = "/"
	}
	query, err := url.ParseQuery(u.RawQuery)
	if err == nil {
		for name := range query {
			switch key := strings.ToLower(name); {
			case strings.HasPrefix(key, "utm_"), key == "gclid", key == "fbclid", key == "yclid":
				query.Del(name)
			}
		}
	}
	u.RawQuery = query.Encode()
	u.ForceQuery = false
	return u.String()
}
