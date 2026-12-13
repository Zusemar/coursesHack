package httpapi

import (
	"context"
	"errors"
	"log"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/service"
	"github.com/go-chi/chi/v5"
)

type statsReader interface {
	Stats(ctx context.Context, userID int64, period string) (service.Stats, error)
}

type statsCountResponse struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Count int    `json:"count"`
}

type statsTopicResponse struct {
	Topic string `json:"topic"`
	Count int    `json:"count"`
}

type statsHeatmapResponse struct {
	From  string         `json:"from"`
	Weeks int            `json:"weeks"`
	Days  map[string]int `json:"days"`
}

type statsResponse struct {
	Period        string               `json:"period"`
	From          string               `json:"from"`
	To            string               `json:"to"`
	Registrations int                  `json:"registrations"`
	Courses       int                  `json:"courses"`
	Saves         int                  `json:"saves"`
	Visits        int                  `json:"visits"`
	ActiveDays    int                  `json:"activeDays"`
	TopTopic      *string              `json:"topTopic"`
	ByTopic       []statsTopicResponse `json:"byTopic"`
	ByKind        []statsCountResponse `json:"byKind"`
	Interests     []string             `json:"interests"`
	Heatmap       statsHeatmapResponse `json:"heatmap"`
	DemoContent   bool                 `json:"demoContent"`
	IsDemo        bool                 `json:"isDemo"`
}

// WithStats mounts GET /api/me/stats.
func WithStats(store statsReader) Module {
	return func(_, personal chi.Router) {
		personal.Get("/api/me/stats", func(w http.ResponseWriter, r *http.Request) {
			period, err := statsPeriod(r.URL.RawQuery)
			if err != nil || hasRequestBody(r) {
				writeAPIError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "Укажите period: month, semester или all")
				return
			}
			ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
			defer cancel()
			result, err := store.Stats(ctx, requestIdentity(ctx).ID, period)
			switch {
			case err == nil:
				writeAPIJSON(w, http.StatusOK, toStatsResponse(result))
			case errors.Is(err, service.ErrCatalogUnavailable):
				log.Printf("stats: %v", err)
				writeAPIError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "Статистика временно недоступна")
			default:
				log.Printf("stats: %v", err)
				writeAPIError(w, http.StatusInternalServerError, "INTERNAL", "Не удалось загрузить статистику")
			}
		})
	}
}

func statsPeriod(rawQuery string) (string, error) {
	query, err := url.ParseQuery(rawQuery)
	if err != nil {
		return "", errInvalidArgument
	}
	if len(query) == 0 {
		return "semester", nil
	}
	period := query.Get("period")
	if len(query) != 1 || len(query["period"]) != 1 || !slices.Contains(service.StatsPeriods, period) {
		return "", errInvalidArgument
	}
	return period, nil
}

func toStatsResponse(s service.Stats) statsResponse {
	topics := make([]statsTopicResponse, len(s.ByTopic))
	for i, item := range s.ByTopic {
		topics[i] = statsTopicResponse{Topic: item.ID, Count: item.Count}
	}
	kinds := make([]statsCountResponse, len(s.ByKind))
	for i, item := range s.ByKind {
		kinds[i] = statsCountResponse(item)
	}
	return statsResponse{
		Period: s.Period, From: s.From.Format(time.DateOnly), To: s.To.Format(time.DateOnly),
		Registrations: s.Registrations, Courses: s.Courses, Saves: s.Saves, Visits: s.Visits, ActiveDays: s.ActiveDays,
		TopTopic: s.TopTopic, ByTopic: topics, ByKind: kinds, Interests: s.Interests,
		Heatmap:     statsHeatmapResponse{From: s.Heatmap.From.Format(time.DateOnly), Weeks: s.Heatmap.Weeks, Days: s.Heatmap.Days},
		DemoContent: s.DemoContent,
	}
}
