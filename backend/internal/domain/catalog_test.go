package domain

import (
	"testing"
	"time"
)

func TestSelectSession(t *testing.T) {
	now := time.Unix(1797000000, 0)
	ongoing := Session{ID: "ongoing", StartsAt: now.Add(-time.Hour), EndsAt: now.Add(time.Hour)}
	later := Session{ID: "later", StartsAt: now.Add(2 * time.Hour), EndsAt: now.Add(3 * time.Hour)}
	ended := Session{ID: "ended", StartsAt: now.Add(-2 * time.Hour), EndsAt: now}
	if selected, hasFuture := SelectSession([]Session{ended, ongoing, later}, now); selected == nil || selected.ID != ongoing.ID || !hasFuture {
		t.Fatalf("expected ongoing preview and later start: %+v, %t", selected, hasFuture)
	}
	if selected, hasFuture := SelectSession([]Session{ended, ongoing}, later.EndsAt); selected == nil || selected.ID != ongoing.ID || hasFuture {
		t.Fatalf("expected latest past session: %+v, %t", selected, hasFuture)
	}
	if selected, hasFuture := SelectSession(nil, now); selected != nil || hasFuture {
		t.Fatalf("expected empty selection: %+v, %t", selected, hasFuture)
	}
}
