package service

import (
	"testing"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
)

func TestHomeHighlights(t *testing.T) {
	now := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	event := func(id, kind string, startsIn time.Duration, edit func(*Activity)) Activity {
		a := Activity{Session: &domain.Session{StartsAt: now.Add(startsIn), EndsAt: now.Add(startsIn + 2*time.Hour)}}
		a.ID, a.Kind = id, kind
		if edit != nil {
			edit(&a)
		}
		return a
	}
	day := 24 * time.Hour
	deadline := now.Add(2 * day)
	events := []Activity{
		event("masterclass", "meetup", day, func(a *Activity) { a.Featured = true }),
		event("meetup", "meetup", day, nil),
		event("external-hack", "hackathon", 2*day, func(a *Activity) { a.External = true }),
		event("winter-hack", "hackathon", 6*day, func(a *Activity) { a.Deadline = &deadline }),
		event("spring-hack", "hackathon", 10*day, nil),
		event("far-hack", "hackathon", 40*day, nil),
		event("late-hack", "hackathon", 12*day, nil),
	}
	got := homeHighlights(events, now)
	var ids []string
	for _, a := range got {
		ids = append(ids, a.ID)
	}
	want := []string{"winter-hack", "masterclass", "spring-hack"}
	if len(ids) != len(want) {
		t.Fatalf("highlights = %v, want %v", ids, want)
	}
	for i := range want {
		if ids[i] != want[i] {
			t.Fatalf("highlights = %v, want %v", ids, want)
		}
	}
	if got := homeHighlights(events[1:2], now); len(got) != 0 {
		t.Fatalf("plain meetup must not be highlighted: %v", got)
	}
}
