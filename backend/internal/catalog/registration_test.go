package catalog

import (
	"testing"
	"time"
)

func TestRegistrationRules(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	past, future := now.Add(-time.Second), now.Add(time.Second)
	limit := 2
	tests := []struct {
		name, state string
		rules       registrationRules
		hasFuture   bool
		occupied    int
		wantSeats   *int
		wantError   error
	}{
		{name: "unlimited", state: "open", rules: registrationRules{enabled: true}, hasFuture: true},
		{name: "with free seats", state: "open", rules: registrationRules{enabled: true, capacity: &limit}, hasFuture: true, wantSeats: &limit},
		{name: "external", state: "external", rules: registrationRules{external: true}, wantError: ErrExternal},
		{name: "disabled", state: "disabled", wantError: ErrRegistrationDisabled},
		{name: "course lesson", state: "disabled", rules: registrationRules{enabled: true, courseLesson: true, capacity: &limit}, hasFuture: true, wantError: ErrRegistrationDisabled},
		{name: "no future session", state: "closed", rules: registrationRules{enabled: true}, wantError: ErrRegistrationClosed},
		{name: "at deadline", state: "closed", rules: registrationRules{enabled: true, deadline: &now}, hasFuture: true, wantError: ErrRegistrationClosed},
		{name: "after deadline", state: "closed", rules: registrationRules{enabled: true, deadline: &past}, hasFuture: true, wantError: ErrRegistrationClosed},
		{name: "before deadline", state: "open", rules: registrationRules{enabled: true, deadline: &future}, hasFuture: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			seats := tc.rules.seatsLeft(tc.occupied)
			switch {
			case seats == nil && tc.wantSeats == nil:
			case seats != nil && tc.wantSeats != nil && *seats == *tc.wantSeats:
			default:
				t.Fatalf("seats = %v, want %v", seats, tc.wantSeats)
			}
			if err := tc.rules.unavailable(now, tc.hasFuture, seats); err != tc.wantError {
				t.Fatalf("availability = %v, want %v", err, tc.wantError)
			}
			if state := tc.rules.state(now, tc.hasFuture, seats); state != tc.state {
				t.Fatalf("state = %q, want %q", state, tc.state)
			}
		})
	}

	rules := registrationRules{enabled: true, capacity: &limit}
	for _, occupied := range []int{limit, limit + 1} {
		seats := rules.seatsLeft(occupied)
		if seats == nil || *seats != 0 || rules.unavailable(now, true, seats) != ErrRegistrationFull {
			t.Fatalf("expected full at %d occupied seats", occupied)
		}
	}
}
