package service

import (
	"testing"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
)

func TestRecommendationsScoreAndTieBreak(t *testing.T) {
	now := time.Unix(1797000000, 0).UTC()
	deadline := now.Add(2 * time.Hour)
	makeActivity := func(id string, startsAt time.Time) ActivityDetail {
		return ActivityDetail{Activity: Activity{
			Activity: domain.Activity{ID: id, Tags: []string{"Go", "go"}, Deadline: &deadline},
			Session:  &domain.Session{StartsAt: startsAt, EndsAt: startsAt.Add(time.Hour)},
		}}
	}
	start := now.Add(time.Hour)
	registered := makeActivity("registered", start)
	registered.Viewer.Registration = &domain.ActivityRegistration{ID: "registration"}
	records := []ActivityDetail{
		makeActivity("b", start), makeActivity("a", start), makeActivity("hidden", start),
		makeActivity("past", now.Add(-2*time.Hour)), registered,
	}
	got := recommend(records, []string{"Go"}, []string{"hidden"}, now, 10)
	if len(got) != 2 || got[0].Activity.ID != "a" || got[1].Activity.ID != "b" {
		t.Fatalf("unexpected recommendations: %+v", got)
	}
	for _, recommendation := range got {
		types := recommendation.Reasons
		if recommendation.Score != 4.8 || len(types) != 3 ||
			types[0].Type != "interest" || types[1].Type != "deadline" || types[2].Type != "soon" {
			t.Fatalf("unexpected score or reasons: %+v", recommendation)
		}
	}
}
