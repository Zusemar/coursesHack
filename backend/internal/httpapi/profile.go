package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
	"github.com/Zusemar/coursesHack/backend/internal/service"
	"github.com/go-chi/chi/v5"
)

type profileService interface {
	Me(context.Context, domain.Identity) (service.ProfileView, error)
	Options(context.Context) ([]string, error)
	Institutes(context.Context) ([]domain.Institute, error)
	SetInterests(context.Context, domain.Identity, []string) ([]string, error)
	AdvanceOnboarding(context.Context, domain.Identity, []string) (service.ProfileView, error)
	CompleteOnboarding(context.Context, domain.Identity, []string, domain.EducationUpdate) (service.ProfileView, error)
	SetEducation(context.Context, domain.Identity, domain.EducationUpdate) (service.ProfileView, error)
	SkipOnboarding(context.Context, domain.Identity) (service.ProfileView, error)
}

type educationRequest struct {
	FromMisis  *bool   `json:"fromMisis"`
	University string  `json:"university"`
	Institute  *string `json:"institute"`
	Group      *string `json:"group"`
}

func (body educationRequest) education(w http.ResponseWriter) (domain.EducationUpdate, bool) {
	if body.FromMisis == nil {
		writeAPIError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "Укажите, учитесь ли вы в МИСИС")
		return domain.EducationUpdate{}, false
	}
	return domain.EducationUpdate{
		FromMisis: *body.FromMisis, University: body.University, InstituteID: body.Institute, Group: body.Group,
	}, true
}

func mountProfile(public, protected chi.Router, profiles profileService) {
	public.Get("/api/interest-options", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
		defer cancel()

		options, err := profiles.Options(ctx)
		writeProfileResult(w, options, err)
	})

	public.Get("/api/institutes", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
		defer cancel()

		institutes, err := profiles.Institutes(ctx)
		result := make([]instituteResponse, 0, len(institutes))
		for _, institute := range institutes {
			result = append(result, newInstituteResponse(institute))
		}
		writeProfileResult(w, result, err)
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
		if body.Step != string(domain.OnboardingInterests) {
			writeAPIError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "Допустимый шаг: interests")
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
		defer cancel()
		if body.Interests != nil && !validateInterests(w, body.Interests) {
			return
		}
		user, err := profiles.AdvanceOnboarding(ctx, requestIdentity(ctx), body.Interests)
		writeProfileResult(w, newProfileResponse(user), err)
	})
	protected.Put("/api/me/onboarding", func(w http.ResponseWriter, r *http.Request) {
		var body onboardingRequest
		if !decodeOnboardingJSON(w, r, &body) {
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
		defer cancel()
		if body.Skip {
			if body.Interests != nil || body.FromMisis != nil || body.University != "" || body.Institute != nil || body.Group != nil {
				writeAPIError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "Пропуск не принимает интересы или данные об учёбе")
				return
			}
			user, err := profiles.SkipOnboarding(ctx, requestIdentity(ctx))
			writeProfileResult(w, newProfileResponse(user), err)
			return
		}
		if !validateInterests(w, body.Interests) {
			return
		}
		education, ok := body.education(w)
		if !ok {
			return
		}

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
	case errors.Is(err, domain.ErrUnknownInstitute):
		writeAPIError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "Выберите институт из справочника")
	case errors.Is(err, domain.ErrInvalidGroup):
		writeAPIError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "Укажите группу как в расписании, например БИВТ-25-4-8 или БПМ-23-РК-1")
	case errors.Is(err, domain.ErrInvalidUniversity):
		writeAPIError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "Укажите название вуза до 120 символов")
	case errors.Is(err, service.ErrProfileUnavailable):
		log.Print("profile: PostgreSQL unavailable")
		writeAPIError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "Профиль временно недоступен")
	default:
		log.Printf("profile: database operation failed (%T)", err)
		writeAPIError(w, http.StatusInternalServerError, "INTERNAL", "Не удалось обработать запрос профиля")
	}
}
