package httpapi

import (
	"github.com/Zusemar/coursesHack/backend/internal/domain"
	"github.com/Zusemar/coursesHack/backend/internal/service"
	"time"
)

type calendarItemResponse struct {
	ID           string    `json:"id"`
	ActivityID   string    `json:"activityId"`
	Title        string    `json:"title"`
	Kind         string    `json:"kind"`
	Color        string    `json:"color"`
	StartsAt     time.Time `json:"startsAt"`
	EndsAt       time.Time `json:"endsAt"`
	Building     *string   `json:"building"`
	Room         *string   `json:"room"`
	PreviousRoom *string   `json:"previousRoom"`
	Mine         bool      `json:"mine"`
	Saved        bool      `json:"saved"`
	External     bool      `json:"external"`
	Status       *string   `json:"status"`
}

type calendarDeadlineResponse struct {
	ID         string    `json:"id"`
	ActivityID *string   `json:"activityId"`
	Href       string    `json:"href"`
	Title      string    `json:"title"`
	Kind       string    `json:"kind"`
	Date       time.Time `json:"date"`
	Mine       bool      `json:"mine"`
}

type itamServiceResponse struct {
	ID    string  `json:"id"`
	Title string  `json:"title"`
	Icon  string  `json:"icon"`
	URL   *string `json:"url"`
	Route *string `json:"route"`
}

type recommendationReasonResponse struct {
	Type   string  `json:"type"`
	Weight float64 `json:"weight"`
	Text   string  `json:"text"`
}

type calendarResponse struct {
	Items     []calendarItemResponse     `json:"items"`
	Deadlines []calendarDeadlineResponse `json:"deadlines"`
	Next      *activityResponse          `json:"next"`
}

func toCalendarResponse(calendar service.Calendar) calendarResponse {
	return calendarResponse{
		Items: mapResponses(calendar.Items, func(item service.CalendarItem) calendarItemResponse { return calendarItemResponse(item) }),
		Deadlines: mapResponses(calendar.Deadlines, func(deadline service.CalendarDeadline) calendarDeadlineResponse {
			var activityID *string
			href := "#/homework/" + deadline.HomeworkID
			if deadline.ActivityID != "" {
				activityID = &deadline.ActivityID
				href = "#/activity/" + deadline.ActivityID
			}
			return calendarDeadlineResponse{
				ID: deadline.ID, ActivityID: activityID, Href: href,
				Title: deadline.Title, Kind: deadline.Kind, Date: deadline.Date, Mine: deadline.Mine,
			}
		}),
		Next: optionalResponse(calendar.Next, toActivityResponse),
	}
}

type recommendationResponse struct {
	Activity activityResponse               `json:"activity"`
	Score    float64                        `json:"score"`
	Reasons  []recommendationReasonResponse `json:"reasons"`
}

func toRecommendationResponse(recommendation service.Recommendation) recommendationResponse {
	return recommendationResponse{Activity: toActivityResponse(recommendation.Activity), Score: recommendation.Score, Reasons: mapResponses(recommendation.Reasons, func(reason service.RecommendationReason) recommendationReasonResponse {
		return recommendationReasonResponse(reason)
	})}
}

type homeResponse struct {
	Upcoming        *activityResponse        `json:"upcoming"`
	Featured        *activityResponse        `json:"featured"`
	Highlights      []activityResponse       `json:"highlights"`
	Highlight       *activityResponse        `json:"highlight"`
	Services        []itamServiceResponse    `json:"services"`
	NewEvents       []activityResponse       `json:"newEvents"`
	Recommendations []recommendationResponse `json:"recommendations"`
	Homework        []homeworkResponse       `json:"homework"`
	HasPreferences  bool                     `json:"hasPreferences"`
	Campus          string                   `json:"campus"`
}

func toHomeResponse(home service.Home) homeResponse {
	return homeResponse{
		Upcoming:        optionalResponse(home.Upcoming, toActivityResponse),
		Featured:        optionalResponse(home.Featured, toActivityResponse),
		Highlights:      mapResponses(home.Highlights, toActivityResponse),
		Highlight:       firstResponse(home.Highlights),
		Services:        mapResponses(home.Services, toITAMServiceResponse),
		NewEvents:       mapResponses(home.NewEvents, toActivityResponse),
		Recommendations: mapResponses(home.Recommendations, toRecommendationResponse),
		Homework:        mapResponses(home.Homework, toHomeworkResponse),
		HasPreferences:  home.HasPreferences,
		Campus:          home.Campus,
	}
}

func firstResponse(items []service.Activity) *activityResponse {
	if len(items) == 0 {
		return nil
	}
	response := toActivityResponse(items[0])
	return &response
}

func toITAMServiceResponse(item domain.ITAMService) itamServiceResponse {
	response := itamServiceResponse{ID: item.ID, Title: item.Title, Icon: item.Icon, URL: item.URL}
	if item.ID == "mentors" {
		route := "#/mentors"
		response.Route = &route
	} else if item.ID == "clubs" {
		route := "#/catalog/club"
		response.Route = &route
	}
	return response
}
