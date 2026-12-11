package catalog

import (
	"context"
	"slices"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/auth"
)

const HomeRecommendationLimit = 6

type Service struct {
	ID    string  `json:"id"`
	Title string  `json:"title"`
	Icon  string  `json:"icon"`
	URL   *string `json:"url"`
	Route *string `json:"route"`
}

type Home struct {
	Upcoming        *Activity        `json:"upcoming"`
	Featured        *Activity        `json:"featured"`
	Services        []Service        `json:"services"`
	NewEvents       []Activity       `json:"newEvents"`
	Recommendations []Recommendation `json:"recommendations"`
	Homework        []struct{}       `json:"homework"`
	HasPreferences  bool             `json:"hasPreferences"`
	Campus          string           `json:"campus"`
}

func (s *Store) Home(ctx context.Context) (Home, error) {
	now := time.Now()
	user := auth.FromContext(ctx)
	if user.ID == 0 {
		records, err := readActivities(ctx, s.db, now, "", "", "", false)
		if err != nil {
			return Home{}, err
		}
		return buildHome(records, now), nil
	}

	records, interests, hidden, err := s.recommendationData(ctx, now, user.ID)
	if err != nil {
		return Home{}, err
	}
	home := buildHome(records, now)
	home.HasPreferences = len(interests) > 0
	home.Recommendations = recommend(records, interests, hidden, now, HomeRecommendationLimit)
	return home, nil
}

func buildHome(records []activityRecord, now time.Time) Home {
	clubRoute := "#/catalog/club"
	home := Home{
		Upcoming:  nextRegisteredActivity(records, now),
		Services:  []Service{{ID: "clubs", Title: "Клубы", Icon: "peaks", Route: &clubRoute}},
		NewEvents: []Activity{}, Recommendations: []Recommendation{}, Homework: []struct{}{},
		Campus: "МИСИС",
	}
	var events []Activity
	for _, record := range records {
		a := record.Activity
		if a.Session == nil || !record.visibleInList(now) {
			continue
		}
		if a.Kind == "course" {
			if !a.External && (home.Featured == nil || compareActivities(a, *home.Featured) < 0) {
				home.Featured = &a
			}
		} else {
			events = append(events, a)
		}
	}
	slices.SortFunc(events, compareActivities)
	home.NewEvents = append(home.NewEvents, events[:min(4, len(events))]...)
	return home
}
