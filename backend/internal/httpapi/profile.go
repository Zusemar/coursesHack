package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime"
	"net"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Zusemar/coursesHack/backend/internal/auth"
	"github.com/Zusemar/coursesHack/backend/internal/profile"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type profileStore interface {
	Me(context.Context, auth.Identity) (profile.User, error)
	Options(context.Context) ([]string, error)
	SetInterests(context.Context, auth.Identity, []string) ([]string, error)
	StartOnboardingInterests(context.Context, auth.Identity) (profile.User, error)
	CompleteOnboarding(context.Context, auth.Identity, []string, profile.Education) (profile.User, error)
	SetEducation(context.Context, auth.Identity, profile.Education) (profile.User, error)
}

type educationRequest struct {
	FromMisis  *bool  `json:"fromMisis"`
	University string `json:"university"`
}

func (body educationRequest) education(w http.ResponseWriter) (profile.Education, bool) {
	university := strings.TrimSpace(body.University)
	if body.FromMisis == nil || strings.ContainsRune(university, 0) || utf8.RuneCountInString(university) > 120 {
		writeAPIError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "Укажите, учитесь ли вы в МИСИС, и название вуза до 120 символов")
		return profile.Education{}, false
	}
	if *body.FromMisis {
		university = ""
	}
	return profile.Education{FromMisis: *body.FromMisis, University: university}, true
}

func mountProfile(router chi.Router, verifier auth.Verifier, store profileStore) {
	router.With(authorize(verifier, false)).Get("/api/interest-options", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()

		options, err := store.Options(ctx)
		writeProfileResult(w, options, err)
	})

	protected := router.With(authorize(verifier, true))
	protected.Get("/api/me", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()

		user, err := store.Me(ctx, auth.FromContext(ctx))
		writeProfileResult(w, user, err)
	})
	protected.Put("/api/me/interests", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Interests []string `json:"interests"`
		}
		if !decodeProfileJSON(w, r, &body) || !validateInterests(w, body.Interests) {
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()

		saved, err := store.SetInterests(ctx, auth.FromContext(ctx), body.Interests)
		writeProfileResult(w, saved, err)
	})
	protected.Put("/api/me/onboarding/step", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Step string `json:"step"`
		}
		if !decodeOnboardingJSON(w, r, &body) {
			return
		}
		if body.Step != "interests" {
			writeAPIError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "Допустимый шаг: interests")
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		user, err := store.StartOnboardingInterests(ctx, auth.FromContext(ctx))
		writeProfileResult(w, user, err)
	})
	protected.Put("/api/me/onboarding", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			educationRequest
			Interests []string `json:"interests"`
		}
		if !decodeOnboardingJSON(w, r, &body) || !validateInterests(w, body.Interests) {
			return
		}
		education, ok := body.education(w)
		if !ok {
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		user, err := store.CompleteOnboarding(ctx, auth.FromContext(ctx), body.Interests, education)
		writeProfileResult(w, user, err)
	})
	protected.Put("/api/me/education", func(w http.ResponseWriter, r *http.Request) {
		var body educationRequest
		if !decodeOnboardingJSON(w, r, &body) {
			return
		}
		education, ok := body.education(w)
		if !ok {
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		user, err := store.SetEducation(ctx, auth.FromContext(ctx), education)
		writeProfileResult(w, user, err)
	})
}

func decodeOnboardingJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	if r.URL.RawQuery != "" {
		writeAPIError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "Этот маршрут не принимает параметры URL")
		return false
	}
	return decodeProfileJSON(w, r, dst)
}

func decodeProfileJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	contentType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || contentType != "application/json" {
		writeAPIError(w, http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE", "Отправьте данные как application/json")
		return false
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil || decoder.Decode(new(json.RawMessage)) != io.EOF {
		writeAPIError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "Проверьте поля JSON")
		return false
	}
	return true
}

func validateInterests(w http.ResponseWriter, interests []string) bool {
	if interests == nil || len(interests) > 20 {
		writeAPIError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "Укажите массив из 0–20 интересов")
		return false
	}
	for _, label := range interests {
		if label == "" || strings.ContainsRune(label, 0) {
			writeAPIError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "Выберите значения из справочника интересов")
			return false
		}
	}
	return true
}

func writeProfileResult(w http.ResponseWriter, data any, err error) {
	switch {
	case err == nil:
		writeAPIJSON(w, http.StatusOK, data)
	case errors.Is(err, profile.ErrUnknownInterest):
		writeAPIError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "Выберите значения из справочника интересов")
	case profileDatabaseUnavailable(err):
		log.Print("profile: PostgreSQL unavailable")
		writeAPIError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "Профиль временно недоступен")
	default:
		log.Printf("profile: database operation failed (%T)", err)
		writeAPIError(w, http.StatusInternalServerError, "INTERNAL", "Не удалось обработать запрос профиля")
	}
}

func profileDatabaseUnavailable(err error) bool {
	var pgErr *pgconn.PgError
	var netErr net.Error
	var connectErr *pgconn.ConnectError
	return errors.Is(err, context.DeadlineExceeded) || errors.As(err, &netErr) ||
		errors.As(err, &connectErr) || pgconn.SafeToRetry(err) ||
		(errors.As(err, &pgErr) && (strings.HasPrefix(pgErr.Code, "08") ||
			pgErr.Code == "57P01" || pgErr.Code == "57P02" || pgErr.Code == "57P03" || pgErr.Code == "53300"))
}
