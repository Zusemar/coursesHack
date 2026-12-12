package domain

import (
	"testing"
	"time"
)

func TestRegistrationRules(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	past, future := now.Add(-time.Second), now.Add(time.Second)
	limit, noSeats := 2, 0
	tests := []struct {
		name, state string
		rules       DirectRegistrationRules
		hasFuture   bool
		occupied    int
		wantSeats   *int
		wantError   error
	}{
		{name: "unlimited", state: "open", rules: DirectRegistrationRules{Enabled: true}, hasFuture: true},
		{name: "with free seats", state: "open", rules: DirectRegistrationRules{Enabled: true, Capacity: &limit}, hasFuture: true, wantSeats: &limit},
		{name: "external", state: "external", rules: DirectRegistrationRules{External: true}, wantError: ErrExternal},
		{name: "disabled", state: "disabled", wantError: ErrRegistrationDisabled},
		{name: "course lesson", state: "disabled", rules: DirectRegistrationRules{Enabled: true, CourseLesson: true, Capacity: &limit}, hasFuture: true, wantError: ErrRegistrationDisabled},
		{name: "no future session", state: "closed", rules: DirectRegistrationRules{Enabled: true}, wantError: ErrRegistrationClosed},
		{name: "at deadline", state: "closed", rules: DirectRegistrationRules{Enabled: true, Deadline: &now}, hasFuture: true, wantError: ErrRegistrationClosed},
		{name: "after deadline", state: "closed", rules: DirectRegistrationRules{Enabled: true, Deadline: &past}, hasFuture: true, wantError: ErrRegistrationClosed},
		{name: "before deadline", state: "open", rules: DirectRegistrationRules{Enabled: true, Deadline: &future}, hasFuture: true},
		{
			name: "external before disabled or closed", state: "external",
			rules:     DirectRegistrationRules{External: true, Deadline: &past, Capacity: &limit},
			occupied:  limit,
			wantError: ErrExternal,
		},
		{
			name: "disabled before closed or full", state: "disabled",
			rules:     DirectRegistrationRules{Deadline: &past, Capacity: &limit},
			occupied:  limit,
			wantSeats: &noSeats,
			wantError: ErrRegistrationDisabled,
		},
		{
			name: "closed before full", state: "closed",
			rules:     DirectRegistrationRules{Enabled: true, Deadline: &now, Capacity: &limit},
			hasFuture: true,
			occupied:  limit,
			wantSeats: &noSeats,
			wantError: ErrRegistrationClosed,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			seats := tc.rules.SeatsLeft(tc.occupied)
			switch {
			case seats == nil && tc.wantSeats == nil:
			case seats != nil && tc.wantSeats != nil && *seats == *tc.wantSeats:
			default:
				t.Fatalf("seats = %v, want %v", seats, tc.wantSeats)
			}
			if err := tc.rules.CheckAvailability(now, tc.hasFuture, seats); err != tc.wantError {
				t.Fatalf("availability = %v, want %v", err, tc.wantError)
			}
			if state := tc.rules.State(now, tc.hasFuture, seats); state != tc.state {
				t.Fatalf("state = %q, want %q", state, tc.state)
			}
		})
	}

	rules := DirectRegistrationRules{Enabled: true, Capacity: &limit}
	for _, occupied := range []int{limit, limit + 1} {
		seats := rules.SeatsLeft(occupied)
		if seats == nil || *seats != 0 || rules.CheckAvailability(now, true, seats) != ErrRegistrationFull {
			t.Fatalf("expected full at %d occupied seats", occupied)
		}
	}
}
