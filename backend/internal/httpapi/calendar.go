package httpapi

import (
	"context"
	"errors"
	"log"
	"net/http"
	"net/url"
	"time"
	_ "time/tzdata" // Include Europe/Moscow in the minimal runtime image.

	"github.com/Zusemar/coursesHack/backend/internal/catalog"
	"github.com/Zusemar/coursesHack/backend/internal/service"
	"github.com/go-chi/chi/v5"
)

type calendarReader interface {
	Calendar(ctx context.Context, start, end time.Time) (catalog.Calendar, error)
}

func mountCalendar(router chi.Router, store calendarReader) {
	moscow, err := time.LoadLocation("Europe/Moscow")
	if err != nil {
		panic(err)
	}
	router.Get("/api/me/calendar", func(w http.ResponseWriter, r *http.Request) {
		start, end, err := calendarRange(r.URL.RawQuery, moscow)
		if err != nil || hasRequestBody(r) {
			writeAPIError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "Укажите from и to в формате ГГГГ-ММ-ДД, не более 31 дня")
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		result, err := store.Calendar(ctx, start, end)
		switch {
		case err == nil:
			writeAPIJSON(w, http.StatusOK, toCalendarResponse(result))
		case errors.Is(err, service.ErrCatalogUnavailable):
			log.Printf("calendar: %v", err)
			writeAPIError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "Календарь временно недоступен")
		default:
			log.Printf("calendar: %v", err)
			writeAPIError(w, http.StatusInternalServerError, "INTERNAL", "Не удалось загрузить календарь")
		}
	})
}

func calendarRange(rawQuery string, location *time.Location) (time.Time, time.Time, error) {
	query, err := url.ParseQuery(rawQuery)
	if err != nil || len(query) != 2 || len(query["from"]) != 1 || len(query["to"]) != 1 {
		return time.Time{}, time.Time{}, errInvalidArgument
	}
	start, startErr := time.ParseInLocation(time.DateOnly, query.Get("from"), location)
	last, lastErr := time.ParseInLocation(time.DateOnly, query.Get("to"), location)
	if startErr != nil || lastErr != nil || last.Before(start) || last.After(start.AddDate(0, 0, 30)) {
		return time.Time{}, time.Time{}, errInvalidArgument
	}
	return start, last.AddDate(0, 0, 1), nil
}
