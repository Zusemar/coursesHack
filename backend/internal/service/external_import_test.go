package service

import (
	"strings"
	"testing"
	"time"
)

func TestNormalizeExternalEvent(t *testing.T) {
	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	at := func(d time.Duration) *time.Time { v := now.Add(d); return &v }
	valid := RawEvent{ExternalID: " e1 ", Title: "  Хакатон \n ML ", URL: "https://example.org/e1", StartsAt: at(48 * time.Hour),
		Tags: []string{"ML", "ml", " "}, Description: "a  b\r\n\r\nc"}

	e, err := NormalizeExternalEvent(valid, "Example", "hackathon", now)
	if err != nil {
		t.Fatal(err)
	}
	if e.ExternalID != "e1" || e.Title != "Хакатон ML" || e.Kind != "hackathon" || e.Organizer != "Example" ||
		strings.Join(e.Tags, ",") != "ml" || e.Description != "a b\n\nc" || !e.EndsAt.Equal(e.StartsAt.Add(time.Hour)) {
		t.Fatalf("normalized: %+v", e)
	}
	if !strings.HasPrefix(e.ActivityID, "ext-") || len(e.ActivityID) != 16 {
		t.Fatalf("activity id %q", e.ActivityID)
	}
	same, _ := NormalizeExternalEvent(valid, "Example", "hackathon", now)
	other, _ := NormalizeExternalEvent(valid, "Other source", "hackathon", now)
	if same.ActivityID != e.ActivityID || same.Hash != e.Hash || other.ActivityID == e.ActivityID {
		t.Fatal("IDs must be stable per source and external ID")
	}
	changed := valid
	changed.StartsAt = at(72 * time.Hour)
	if moved, _ := NormalizeExternalEvent(changed, "Example", "hackathon", now); moved.Hash == e.Hash || moved.ActivityID != e.ActivityID {
		t.Fatal("a new date must change the hash, not the ID")
	}

	for name, mutate := range map[string]func(*RawEvent){
		"no id":         func(r *RawEvent) { r.ExternalID = "" },
		"no title":      func(r *RawEvent) { r.Title = " " },
		"no link":       func(r *RawEvent) { r.URL = "" },
		"plain http":    func(r *RawEvent) { r.URL = "http://example.org/e1" },
		"no dates":      func(r *RawEvent) { r.StartsAt = nil },
		"past event":    func(r *RawEvent) { r.StartsAt = at(-48 * time.Hour) },
		"past deadline": func(r *RawEvent) { r.StartsAt, r.Deadline = nil, at(-time.Hour) },
		"unknown kind":  func(r *RawEvent) { r.Kind = "course" },
	} {
		raw := valid
		mutate(&raw)
		if _, err := NormalizeExternalEvent(raw, "Example", "hackathon", now); err == nil {
			t.Errorf("%s: expected rejection", name)
		}
	}
	deadlineOnly := valid
	deadlineOnly.StartsAt, deadlineOnly.Deadline, deadlineOnly.Kind = nil, at(24*time.Hour), "internship"
	if e, err := NormalizeExternalEvent(deadlineOnly, "Example", "meetup", now); err != nil || e.StartsAt != nil || e.Kind != "internship" {
		t.Fatalf("deadline-only internship: %+v, %v", e, err)
	}
}

func TestInternshipObservation(t *testing.T) {
	now := time.Date(2026, 12, 12, 13, 0, 0, 0, time.UTC)
	r := RawEvent{ExternalID: "id", Title: "Go", URL: "https://example.org/jobs"}
	check := func(want bool) ExternalEvent {
		t.Helper()
		e, err := NormalizeExternalEvent(r, "jobs", "internship", now)
		if (err == nil) != want {
			t.Fatalf("%+v %v", e, err)
		}
		return e
	}
	e := check(true)
	if e.Deadline != nil || e.StartsAt != nil || e.VisibleUntil == nil || !e.VisibleUntil.Equal(now.Add(internshipWindow)) {
		t.Fatal(e)
	}
	r.Observation = &Observation{LastSeenAt: now, DeadlineOn: "2026-12-12"}
	check(false)
	r.ObservationSource = "jobs"
	e = check(true)
	if e.DeadlineOn != "2026-12-12" || e.Deadline != nil || e.VisibleUntil != nil {
		t.Fatal(e)
	}
	r.Observation.DeadlineOn = "2026-12-11"
	check(false)
	r.Observation.DeadlineOn = "2026-02-30"
	check(false)
	r.Observation.DeadlineOn = ""
	check(false)
	past, future := now.Add(-time.Hour), now.Add(time.Hour)
	r.StartsAt, r.Deadline = &future, &past
	check(false)
	r.Deadline = &future
	check(true)
	r.Observation.ExpiresAt = &future
	check(false)
	r.Observation = nil
	r.StartsAt, r.Deadline = nil, nil
	r.Kind = "meetup"
	check(false)
}

func TestHackathonCalendarDays(t *testing.T) {
	now := time.Date(2026, 12, 12, 21, 0, 0, 0, time.UTC)
	raw := RawEvent{ExternalID: "day", Title: "CTF", Kind: "hackathon", URL: "https://example.org/ctf", DeadlineOn: "2026-12-13", StartsOn: "2026-12-20"}
	e, err := NormalizeExternalEvent(raw, "hackrus", "hackathon", now)
	if err != nil || e.StartsAt != nil || e.Deadline != nil || e.StartsOn != raw.StartsOn || e.DeadlineOn != raw.DeadlineOn {
		t.Fatalf("%+v %v", e, err)
	}
	for _, day := range []string{"2026-12-12", "2026-13-01", "2027-02-29"} {
		raw.DeadlineOn = day
		if _, err := NormalizeExternalEvent(raw, "hackrus", "hackathon", now); err == nil {
			t.Errorf("accepted %s", day)
		}
	}
	raw.DeadlineOn = ""
	raw.StartsAt = &now
	if _, err := NormalizeExternalEvent(raw, "hackrus", "hackathon", now); err == nil {
		t.Error("accepted conflicting dates")
	}
}
