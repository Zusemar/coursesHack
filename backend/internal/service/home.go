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
	Highlights      []Activity
	Services        []domain.ITAMService
	NewEvents       []Activity
	Recommendations []Recommendation
	Homework        []domain.Homework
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
	open, err := s.repository.OpenHomework(ctx, viewerID)
	if err != nil {
		return Home{}, err
	}
	home.Homework = open[:min(2, len(open))]
	return home, nil
}

func buildHome(records []ActivityDetail, now time.Time) Home {
	home := Home{
		Upcoming: nextRegisteredActivity(records, now),
		Services: []domain.ITAMService{
			{ID: "mentors", Title: "Менторы", Icon: "cap"},
			{ID: "clubs", Title: "Клубы", Icon: "users"},
		},
		Highlights: []Activity{}, NewEvents: []Activity{}, Recommendations: []Recommendation{}, Homework: []domain.Homework{},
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
	home.Highlights = homeHighlights(events, now)
	var rest []Activity
	for _, a := range events {
		if !slices.ContainsFunc(home.Highlights, func(h Activity) bool { return h.ID == a.ID }) {
			rest = append(rest, a)
		}
	}
	home.NewEvents = append(home.NewEvents, rest[:min(4, len(rest))]...)
	return home
}

const (
	highlightLimit   = 3
	highlightHorizon = 30 * 24 * time.Hour
	closingSoon      = 3 * 24 * time.Hour
)

// homeHighlights выбирает крупные события внутри вуза для блока «Скоро»: хакатоны и события
// с флагом featured, которые начинаются в ближайшие 30 дней. Внешние события сюда не попадают.
// Хакатон, приём заявок на который закрывается в ближайшие 3 дня, идёт первым.
// events уже отсортированы по началу и содержат только не закончившиеся события.
func homeHighlights(events []Activity, now time.Time) []Activity {
	var soon, rest []Activity
	for _, a := range events {
		if a.External || (!a.Featured && a.Kind != "hackathon") || a.Session.StartsAt.After(now.Add(highlightHorizon)) {
			continue
		}
		if a.Deadline != nil && a.Deadline.After(now) && a.Deadline.Sub(now) <= closingSoon {
			soon = append(soon, a)
		} else {
			rest = append(rest, a)
		}
	}
	highlights := append(soon, rest...)
	return append([]Activity{}, highlights[:min(highlightLimit, len(highlights))]...)
}
