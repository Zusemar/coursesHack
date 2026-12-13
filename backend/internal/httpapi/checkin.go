package httpapi

import (
	"context"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
	"github.com/Zusemar/coursesHack/backend/internal/service"
	"github.com/go-chi/chi/v5"
)

type attendanceResponse struct {
	ID          string    `json:"id"`
	ActivityID  string    `json:"activityId"`
	SessionID   string    `json:"sessionId"`
	CheckedInAt time.Time `json:"checkedInAt"`
}

type visitResponse struct {
	attendanceResponse
	Title    string    `json:"title"`
	Art      string    `json:"art"`
	Color    string    `json:"color"`
	StartsAt time.Time `json:"startsAt"`
	IsDemo   bool      `json:"isDemo"`
}

func WithCheckins(s *service.Checkins) Module {
	return func(_, personal chi.Router) {
		personal.Post("/api/checkins", func(w http.ResponseWriter, r *http.Request) {
			d, ok := strictJSONDecoder(w, r, 1024)
			if !ok {
				return
			}
			var body struct {
				SessionID string `json:"sessionId"`
				Code      string `json:"code"`
			}
			if r.URL.RawQuery != "" || d.Decode(&body) != nil || d.Decode(new(any)) != io.EOF ||
				len(body.SessionID) > 100 || !slug.MatchString(body.SessionID) ||
				len(body.Code) != 6 || !integer.MatchString(body.Code) {
				writeActivityActionError(w, errInvalidArgument)
				return
			}
			ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
			defer cancel()
			a, err := s.Confirm(ctx, requestIdentity(ctx).ID, body.SessionID, body.Code)
			switch {
			case err == nil:
				writeAPIJSON(w, 200, attendanceResponse(a))
			case errors.Is(err, service.ErrTooManyAttempts):
				writeAPIError(w, 429, "RATE_LIMITED", "Слишком много попыток. Попробуй через минуту")
			case errors.Is(err, service.ErrWrongCode):
				writeAPIError(w, 409, "WRONG_CODE", "Код неверный или уже не действует")
			case errors.Is(err, service.ErrNotRegistered):
				writeAPIError(w, 403, "NOT_REGISTERED", "Сначала запишись на занятие или курс")
			case errors.Is(err, domain.ErrResourceNotFound), errors.Is(err, domain.ErrExternal):
				writeActivityActionError(w, err)
			default:
				writeAPIError(w, 503, "UNAVAILABLE", "Чекин временно недоступен")
			}
		})
		personal.Get("/api/me/attendances", activityActionHandler("", func(ctx context.Context, user domain.Identity, _ string) (any, int, error) {
			visits, err := s.Visits(ctx, user.ID)
			if err != nil {
				return nil, 0, service.ErrParticipationUnavailable
			}
			return mapResponses(visits, func(v service.Visit) visitResponse {
				return visitResponse{attendanceResponse(v.Attendance), v.Title, v.Art, v.Color, v.StartsAt, v.IsDemo}
			}), 200, nil
		}))
	}
}

type checkinOptionResponse struct {
	ID         string    `json:"id"`
	ActivityID string    `json:"activityId"`
	Title      string    `json:"title"`
	StartsAt   time.Time `json:"startsAt"`
	EndsAt     time.Time `json:"endsAt"`
}

type checkinOptionsReader interface {
	CheckinOptions(context.Context, int64) ([]service.CheckinOption, error)
}

func mountCheckinOptions(router chi.Router, reader checkinOptionsReader) {
	router.Get("/api/me/checkin-options", activityActionHandler("", func(ctx context.Context, user domain.Identity, _ string) (any, int, error) {
		options, err := reader.CheckinOptions(ctx, user.ID)
		if err != nil {
			return nil, 0, service.ErrParticipationUnavailable
		}
		return mapResponses(options, func(option service.CheckinOption) checkinOptionResponse {
			return checkinOptionResponse(option)
		}), http.StatusOK, nil
	}))
}
