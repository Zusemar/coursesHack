package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
	"github.com/Zusemar/coursesHack/backend/internal/service"
	"github.com/go-chi/chi/v5"
)

type requestActions interface {
	SendMentorRequest(ctx context.Context, user domain.Identity, mentorID *string, goal, details string) (service.MentorRequest, error)
	MentorRequests(ctx context.Context, userID int64) ([]service.MentorRequest, error)
	SendFeedback(ctx context.Context, user domain.Identity, kind string, subject *string, text string) (service.Feedback, error)
}

type mentorRequestResponse struct {
	ID          string    `json:"id"`
	MentorID    *string   `json:"mentorId"`
	MentorName  *string   `json:"mentorName"`
	Goal        string    `json:"goal"`
	Details     string    `json:"details"`
	Status      string    `json:"status"`
	StatusLabel string    `json:"statusLabel"`
	CreatedAt   time.Time `json:"createdAt"`
}

type feedbackResponse struct {
	ID        string    `json:"id"`
	Type      string    `json:"type"`
	Subject   *string   `json:"subject"`
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"createdAt"`
}

var mentorRequestLabels = map[string]string{
	domain.MentorRequestReview: "У координатора",
	"matched":                  "Ментор назначен",
	"declined":                 "Отклонена",
}

func toMentorRequestResponse(r service.MentorRequest) mentorRequestResponse {
	return mentorRequestResponse{r.ID, r.MentorID, r.MentorName, r.Goal, r.Details, r.Status, mentorRequestLabels[r.Status], r.CreatedAt}
}

// WithRequests mounts POST /api/mentor-requests, GET /api/me/mentor-requests and POST /api/feedback.
func WithRequests(s requestActions) Module {
	return func(_, personal chi.Router) {
		personal.Post("/api/mentor-requests", func(w http.ResponseWriter, r *http.Request) {
			var body struct {
				MentorID *string `json:"mentorId"`
				Goal     string  `json:"goal"`
				Details  string  `json:"details"`
			}
			if !decodeRequestBody(w, r, &body) {
				return
			}
			ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
			defer cancel()
			result, err := s.SendMentorRequest(ctx, requestIdentity(ctx), body.MentorID, body.Goal, body.Details)
			if err != nil {
				writeRequestError(w, err)
				return
			}
			writeAPIJSON(w, http.StatusCreated, toMentorRequestResponse(result))
		})
		personal.Get("/api/me/mentor-requests", func(w http.ResponseWriter, r *http.Request) {
			if r.URL.RawQuery != "" || hasRequestBody(r) {
				writeAPIError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "Запрос не принимает параметров")
				return
			}
			ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
			defer cancel()
			result, err := s.MentorRequests(ctx, requestIdentity(ctx).ID)
			if err != nil {
				writeRequestError(w, err)
				return
			}
			response := mapResponses(result, toMentorRequestResponse)
			if response == nil {
				response = []mentorRequestResponse{}
			}
			writeAPIJSON(w, http.StatusOK, response)
		})
		personal.Post("/api/feedback", func(w http.ResponseWriter, r *http.Request) {
			var body struct {
				Type    string  `json:"type"`
				Subject *string `json:"subject"`
				Text    string  `json:"text"`
			}
			if !decodeRequestBody(w, r, &body) {
				return
			}
			ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
			defer cancel()
			result, err := s.SendFeedback(ctx, requestIdentity(ctx), body.Type, body.Subject, body.Text)
			if err != nil {
				writeRequestError(w, err)
				return
			}
			writeAPIJSON(w, http.StatusCreated, feedbackResponse(result))
		})
	}
}

// decodeRequestBody reads exactly one JSON object of at most 16 KiB without unknown fields.
func decodeRequestBody(w http.ResponseWriter, r *http.Request, body any) bool {
	if r.URL.RawQuery != "" {
		writeAPIError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "Запрос не принимает параметров")
		return false
	}
	decoder, ok := strictJSONDecoder(w, r, 16<<10)
	if !ok {
		return false
	}
	var raw json.RawMessage
	if err := decoder.Decode(&raw); err != nil || !bytes.HasPrefix(raw, []byte("{")) ||
		decoder.Decode(new(json.RawMessage)) != io.EOF || strictUnmarshal(raw, body) != nil {
		writeAPIError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "Некорректное тело запроса")
		return false
	}
	return true
}

func strictUnmarshal(raw json.RawMessage, body any) error {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	return decoder.Decode(body)
}

func writeRequestError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidMentorGoal):
		writeAPIError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "Выберите, с чем нужна помощь")
	case errors.Is(err, domain.ErrShortMentorDetails):
		writeAPIError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "Опишите запрос хотя бы парой предложений")
	case errors.Is(err, domain.ErrLongMentorDetails), errors.Is(err, domain.ErrLongFeedback):
		writeAPIError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "Текст слишком длинный — сократите до 2000 символов")
	case errors.Is(err, domain.ErrMentorClosed):
		writeAPIError(w, http.StatusConflict, "CLOSED", "Ментор сейчас не принимает заявки")
	case errors.Is(err, domain.ErrUnknownMentor):
		writeAPIError(w, http.StatusNotFound, "NOT_FOUND", "Ментор не найден")
	case errors.Is(err, domain.ErrInvalidFeedbackType):
		writeAPIError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "Выберите тип обращения")
	case errors.Is(err, domain.ErrShortFeedback):
		writeAPIError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "Напишите пару слов")
	case errors.Is(err, domain.ErrLongFeedbackSubject):
		writeAPIError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "Тема слишком длинная")
	case errors.Is(err, service.ErrRequestsUnavailable):
		log.Printf("requests: %v", err)
		writeAPIError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "Сервис заявок временно недоступен")
	default:
		log.Printf("requests: %v", err)
		writeAPIError(w, http.StatusInternalServerError, "INTERNAL", "Не удалось сохранить заявку")
	}
}
