package domain

import (
	"testing"
	"time"
)

func TestImportRejectionDateRules(t *testing.T) {
	now := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	past, future := now.Add(-time.Hour), now.Add(time.Hour)
	tests := []struct {
		name, kind           string
		start, end, deadline *time.Time
		want                 string
	}{
		{name: "internship without dates", kind: "internship"},
		{name: "internship with a future deadline", kind: "internship", deadline: &future},
		{name: "internship with an expired deadline", kind: "internship", deadline: &past, want: "past_deadline"},
		{name: "internship with only an expired end", kind: "internship", end: &past, want: "past_event"},
		{name: "meetup without dates", kind: "meetup", want: "missing_start_and_deadline"},
		{name: "hackathon without dates", kind: "hackathon", want: "missing_start_and_deadline"},
		{name: "meetup with a future start", kind: "meetup", start: &future},
		{name: "hackathon with an expired deadline", kind: "hackathon", deadline: &past, want: "past_deadline"},
		{name: "unknown kind", kind: "vacancy", want: "unsupported_kind"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			event := Event{ExternalID: "source-id", Title: "Activity", URL: "https://example.com/activity",
				Kind: test.kind, StartsAt: test.start, EndsAt: test.end, Deadline: test.deadline}
			if got := ImportRejection(event, now); got != test.want {
				t.Errorf("ImportRejection = %q, want %q", got, test.want)
			}
		})
	}
}
