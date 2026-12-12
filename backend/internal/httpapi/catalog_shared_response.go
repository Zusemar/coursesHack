package httpapi

import "github.com/Zusemar/coursesHack/backend/internal/catalog"

// Calendar, Home and Recommendations still use the legacy store. Their
// embedded activities use the same wire projection as catalog cards.
type calendarResponse struct {
	Items     []catalog.CalendarItem     `json:"items"`
	Deadlines []catalog.CalendarDeadline `json:"deadlines"`
	Next      *activityResponse          `json:"next"`
}

func toCalendarResponse(calendar catalog.Calendar) calendarResponse {
	return calendarResponse{Items: calendar.Items, Deadlines: calendar.Deadlines, Next: optionalResponse(calendar.Next, toActivityResponse)}
}

type recommendationResponse struct {
	Activity activityResponse               `json:"activity"`
	Score    float64                        `json:"score"`
	Reasons  []catalog.RecommendationReason `json:"reasons"`
}

func toRecommendationResponse(recommendation catalog.Recommendation) recommendationResponse {
	return recommendationResponse{Activity: toActivityResponse(recommendation.Activity), Score: recommendation.Score, Reasons: recommendation.Reasons}
}

type homeResponse struct {
	Upcoming        *activityResponse        `json:"upcoming"`
	Featured        *activityResponse        `json:"featured"`
	Services        []catalog.Service        `json:"services"`
	NewEvents       []activityResponse       `json:"newEvents"`
	Recommendations []recommendationResponse `json:"recommendations"`
	Homework        []struct{}               `json:"homework"`
	HasPreferences  bool                     `json:"hasPreferences"`
	Campus          string                   `json:"campus"`
}

func toHomeResponse(home catalog.Home) homeResponse {
	return homeResponse{
		Upcoming:        optionalResponse(home.Upcoming, toActivityResponse),
		Featured:        optionalResponse(home.Featured, toActivityResponse),
		Services:        home.Services,
		NewEvents:       mapResponses(home.NewEvents, toActivityResponse),
		Recommendations: mapResponses(home.Recommendations, toRecommendationResponse),
		Homework:        home.Homework,
		HasPreferences:  home.HasPreferences,
		Campus:          home.Campus,
	}
}
