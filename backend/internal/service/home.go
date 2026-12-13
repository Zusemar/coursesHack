package service

import (
	"context"
	"slices"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
)

const HomeRecommendationLimit = 6

type Home struct {
	Upcoming        *Activity
	Featured        *Activity
	Services        []domain.ITAMService
	NewEvents       []Activity
	Recommendations []Recommendation
	Homework        []struct{}
	HasPreferences  bool
	Campus          string
}

func (s *StudentFeed) Home(ctx context.Context, viewerID int64) (Home, error) {
	now := time.Now()
	if viewerID == 0 {
		records, err := s.loadActivities(ctx, now, viewerID)
		if err != nil {
			return Home{}, err
		}
		return buildHome(records, now), nil
	}

	data, err := s.repository.LoadRecommendationData(ctx, now, viewerID)
	if err != nil {
		return Home{}, err
	}
	records := prepareFeedActivities(data.Activities, now)
	home := buildHome(records, now)
	home.HasPreferences = len(data.Interests) > 0
	home.Recommendations = recommend(records, data, now, HomeRecommendationLimit)
	return home, nil
}

func buildHome(records []ActivityDetail, now time.Time) Home {
	home := Home{
		Upcoming: nextRegisteredActivity(records, now),
		Services: []domain.ITAMService{
			{ID: "mentors", Title: "Менторы", Icon: "chat"},
			{ID: "clubs", Title: "Клубы", Icon: "peaks"},
		},
		NewEvents: []Activity{}, Recommendations: []Recommendation{}, Homework: []struct{}{},
		Campus: "МИСИС",
	}
	var events []Activity
	for _, record := range records {
		a := record.Activity
		if a.Session == nil || !record.VisibleInList(now) {
			continue
		}
		if a.Kind == "course" {
			if !a.External && (home.Featured == nil || CompareActivities(a, *home.Featured) < 0) {
				home.Featured = &a
			}
		} else {
			events = append(events, a)
		}
	}
	slices.SortFunc(events, CompareActivities)
	home.NewEvents = append(home.NewEvents, events[:min(4, len(events))]...)
	return home
}
