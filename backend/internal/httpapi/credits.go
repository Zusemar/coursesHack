package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"regexp"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
	"github.com/Zusemar/coursesHack/backend/internal/service"
	"github.com/go-chi/chi/v5"
)

var creditID = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

type creditService interface {
	Options(ctx context.Context, userID int64) (service.CreditOptions, error)
	List(ctx context.Context, userID int64) ([]service.CreditApplication, error)
	Get(ctx context.Context, userID int64, id string) (service.CreditApplication, error)
	Save(ctx context.Context, userID int64, id string, draft service.CreditDraft) (service.CreditApplication, error)
}

type creditTypeResponse struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Hint  string `json:"hint"`
}

type creditOptionsResponse struct {
	Types        []creditTypeResponse `json:"types"`
	FromVisits   []string             `json:"fromVisits"`
	Competitions []string             `json:"competitions"`
	Rules        []string             `json:"rules"`
	Statuses     map[string]string    `json:"statuses"`
}

type creditApplicationResponse struct {
	ID           string     `json:"id"`
	Type         *string    `json:"type"`
	Competition  string     `json:"competition"`
	Result       string     `json:"result"`
	Contribution string     `json:"contribution"`
	Proofs       []string   `json:"proofs"`
	Semester     string     `json:"semester"`
	Status       string     `json:"status"`
	StatusLabel  string     `json:"statusLabel"`
	Comment      string     `json:"comment"`
	CreatedAt    time.Time  `json:"createdAt"`
	UpdatedAt    time.Time  `json:"updatedAt"`
	SubmittedAt  *time.Time `json:"submittedAt"`
}

type creditApplicationRequest struct {
	Type         *string  `json:"type"`
	Competition  string   `json:"competition"`
	Result       string   `json:"result"`
	Contribution string   `json:"contribution"`
	Proofs       []string `json:"proofs"`
	Submit       bool     `json:"submit"`
}

func nonNil(items []string) []string {
	if items == nil {
		return []string{}
	}
	return items
}

func toCreditApplicationResponse(a service.CreditApplication) creditApplicationResponse {
	return creditApplicationResponse{
		ID: a.ID, Type: a.Type, Competition: a.Competition, Result: a.Result, Contribution: a.Contribution,
		Proofs: nonNil(a.Proofs), Semester: a.Semester, Status: a.Status, StatusLabel: service.CreditStatusLabels[a.Status],
		Comment: a.Comment, CreatedAt: a.CreatedAt, UpdatedAt: a.UpdatedAt, SubmittedAt: a.SubmittedAt,
	}
}

// WithCredits mounts the subject credit ("перезачёт") routes for signed-in students.
func WithCredits(credits creditService) Module {
	return func(_, personal chi.Router) {
		personal.Get("/api/credits/options", creditHandler(false, func(ctx context.Context, uid int64, _ string) (any, int, error) {
			options, err := credits.Options(ctx, uid)
			if err != nil {
				return nil, 0, err
			}
			return creditOptionsResponse{
				Types:        mapResponses(options.Types, func(t service.CreditType) creditTypeResponse { return creditTypeResponse(t) }),
				FromVisits:   nonNil(options.FromVisits),
				Competitions: nonNil(options.Competitions),
				Rules:        nonNil(options.Rules),
				Statuses:     service.CreditStatusLabels,
			}, http.StatusOK, nil
		}))
		personal.Get("/api/me/credit-applications", creditHandler(false, func(ctx context.Context, uid int64, _ string) (any, int, error) {
			apps, err := credits.List(ctx, uid)
			if err != nil {
				return nil, 0, err
			}
			result := mapResponses(apps, toCreditApplicationResponse)
			if result == nil {
				result = []creditApplicationResponse{}
			}
			return result, http.StatusOK, nil
		}))
		personal.Get("/api/me/credit-applications/{applicationId}", creditHandler(true, func(ctx context.Context, uid int64, id string) (any, int, error) {
			app, err := credits.Get(ctx, uid, id)
			return toCreditApplicationResponse(app), http.StatusOK, err
		}))
		save := func(withID bool, status int) http.HandlerFunc {
			return func(w http.ResponseWriter, r *http.Request) {
				decoder, ok := strictJSONDecoder(w, r, 16<<10)
				if !ok {
					return
				}
				var body creditApplicationRequest
				if err := decoder.Decode(&body); err != nil || decoder.Decode(new(json.RawMessage)) != io.EOF {
					writeCreditError(w, errInvalidArgument)
					return
				}
				creditHandler(withID, func(ctx context.Context, uid int64, id string) (any, int, error) {
					app, err := credits.Save(ctx, uid, id, service.CreditDraft{
						Type: body.Type, Competition: body.Competition, Result: body.Result,
						Contribution: body.Contribution, Proofs: body.Proofs, Submit: body.Submit,
					})
					return toCreditApplicationResponse(app), status, err
				}).ServeHTTP(w, r)
			}
		}
		personal.Post("/api/me/credit-applications", save(false, http.StatusCreated))
		personal.Put("/api/me/credit-applications/{applicationId}", save(true, http.StatusOK))
	}
}

type creditAction func(ctx context.Context, uid int64, id string) (any, int, error)

// creditHandler rejects query strings, validates the path id and maps service errors.
// GET handlers must not carry a body; POST and PUT decode theirs before calling it.
func creditHandler(withID bool, action creditAction) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RawQuery != "" || (r.Method == http.MethodGet && hasRequestBody(r)) {
			writeCreditError(w, errInvalidArgument)
			return
		}
		var id string
		if withID {
			if id = chi.URLParam(r, "applicationId"); !creditID.MatchString(id) {
				writeCreditError(w, domain.ErrResourceNotFound)
				return
			}
		}
		ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
		defer cancel()
		body, status, err := action(ctx, requestIdentity(ctx).ID, id)
		if err != nil {
			writeCreditError(w, err)
			return
		}
		writeAPIJSON(w, status, body)
	}
}

func writeCreditError(w http.ResponseWriter, err error) {
	var incomplete *service.CreditIncompleteError
	switch {
	case errors.As(err, &incomplete):
		writeAPIError(w, http.StatusUnprocessableEntity, "INVALID", incomplete.Error())
	case errors.Is(err, errInvalidArgument):
		writeAPIError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "Некорректный запрос")
	case errors.Is(err, service.ErrCreditInvalid):
		writeAPIError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "Проверьте заявку: слишком длинный текст или больше 10 подтверждений")
	case errors.Is(err, service.ErrCreditUnknownType):
		writeAPIError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "Неизвестный тип достижения")
	case errors.Is(err, domain.ErrResourceNotFound):
		writeAPIError(w, http.StatusNotFound, "NOT_FOUND", "Заявка не найдена")
	case errors.Is(err, service.ErrCreditsForbidden):
		writeAPIError(w, http.StatusForbidden, "NOT_MISIS", "Перезачёт доступен только студентам МИСИС")
	case errors.Is(err, service.ErrCreditLocked):
		writeAPIError(w, http.StatusConflict, "LOCKED", "Заявка уже у комиссии, изменить её нельзя")
	case errors.Is(err, service.ErrCreditsUnavailable):
		log.Printf("credits: %v", err)
		writeAPIError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "Перезачёт временно недоступен")
	default:
		log.Printf("credits: %v", err)
		writeAPIError(w, http.StatusInternalServerError, "INTERNAL", "Не удалось обработать заявку")
	}
}
