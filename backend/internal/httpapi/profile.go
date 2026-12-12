package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
	"github.com/Zusemar/coursesHack/backend/internal/service"
	"github.com/go-chi/chi/v5"
)

type profileService interface {
	Me(context.Context, domain.Identity) (service.ProfileView, error)
	Options(context.Context) ([]string, error)
	SetInterests(context.Context, domain.Identity, []string) ([]string, error)
	StartOnboardingInterests(context.Context, domain.Identity) (service.ProfileView, error)
	CompleteOnboarding(context.Context, domain.Identity, []string, domain.Education) (service.ProfileView, error)
	SetEducation(context.Context, domain.Identity, domain.Education) (service.ProfileView, error)
}

type educationRequest struct {
	FromMisis  *bool  `json:"fromMisis"`
	University string `json:"university"`
}

func (body educationRequest) education(w http.ResponseWriter) (domain.Education, bool) {
	university := strings.TrimSpace(body.University)
	if body.FromMisis == nil || strings.ContainsRune(university, 0) || utf8.RuneCountInString(university) > 120 {
		writeAPIError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "Укажите, учитесь ли вы в МИСИС, и название вуза до 120 символов")
		return domain.Education{}, false
	}
	return domain.Education{FromMisis: *body.FromMisis, University: university}, true
}

func mountProfile(public, protected chi.Router, profiles profileService) {
	public.Get("/api/interest-options", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
		defer cancel()

		options, err := profiles.Options(ctx)
		writeProfileResult(w, options, err)
	})

	protected.Get("/api/me", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
		defer cancel()

		user, err := profiles.Me(ctx, requestIdentity(ctx))
		writeProfileResult(w, newProfileResponse(user), err)
	})
	protected.Put("/api/me/interests", func(w http.ResponseWriter, r *http.Request) {
		var body interestsRequest
		if !decodeProfileJSON(w, r, &body) || !validateInterests(w, body.Interests) {
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
		defer cancel()

		saved, err := profiles.SetInterests(ctx, requestIdentity(ctx), body.Interests)
		writeProfileResult(w, saved, err)
	})
	protected.Put("/api/me/onboarding/step", func(w http.ResponseWriter, r *http.Request) {
		var body onboardingStepRequest
		if !decodeOnboardingJSON(w, r, &body) {
			return
		}
		if body.Step != "interests" {
			writeAPIError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "Допустимый шаг: interests")
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
		defer cancel()
		user, err := profiles.StartOnboardingInterests(ctx, requestIdentity(ctx))
		writeProfileResult(w, newProfileResponse(user), err)
	})
	protected.Put("/api/me/onboarding", func(w http.ResponseWriter, r *http.Request) {
		var body onboardingRequest
		if !decodeOnboardingJSON(w, r, &body) || !validateInterests(w, body.Interests) {
			return
		}
		education, ok := body.education(w)
		if !ok {
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
		defer cancel()
		user, err := profiles.CompleteOnboarding(ctx, requestIdentity(ctx), body.Interests, education)
		writeProfileResult(w, newProfileResponse(user), err)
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

		ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
		defer cancel()
		user, err := profiles.SetEducation(ctx, requestIdentity(ctx), education)
		writeProfileResult(w, newProfileResponse(user), err)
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
	decoder, ok := strictJSONDecoder(w, r, 8<<10)
	if !ok {
		return false
	}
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
	case errors.Is(err, domain.ErrUnknownInterest):
		writeAPIError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "Выберите значения из справочника интересов")
	case errors.Is(err, service.ErrProfileUnavailable):
		log.Print("profile: PostgreSQL unavailable")
		writeAPIError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "Профиль временно недоступен")
	default:
		log.Printf("profile: database operation failed (%T)", err)
		writeAPIError(w, http.StatusInternalServerError, "INTERNAL", "Не удалось обработать запрос профиля")
	}
}
