package httpapi

import (
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/auth"
	"github.com/Zusemar/coursesHack/backend/internal/catalog"
	"github.com/Zusemar/coursesHack/backend/internal/domain"
	"github.com/go-chi/chi/v5"
)

type activityActions interface {
	Register(context.Context, auth.Identity, string) (catalog.Registration, bool, error)
	CancelRegistration(context.Context, auth.Identity, string) error
	SaveActivity(context.Context, auth.Identity, string) (catalog.SavedActivity, bool, error)
	RemoveSavedActivity(context.Context, auth.Identity, string) error
	SetEnrollment(context.Context, auth.Identity, string, bool) error
	MyCourses(context.Context) ([]catalog.MyCourse, error)
}

type activityAction func(context.Context, auth.Identity, string) (body any, status int, err error)

func mountActivityActions(router chi.Router, store activityActions) {
	router.Post("/api/activities/{activityId}/registrations", activityActionHandler("activityId",
		func(ctx context.Context, user auth.Identity, id string) (any, int, error) {
			record, created, err := store.Register(ctx, user, id)
			return record, creationStatus(created), err
		}))
	router.Delete("/api/activities/{activityId}/registrations/me", activityActionHandler("activityId",
		func(ctx context.Context, user auth.Identity, id string) (any, int, error) {
			return removedLink(store.CancelRegistration(ctx, user, id))
		}))
	router.Put("/api/activities/{activityId}/saved/me", activityActionHandler("activityId",
		func(ctx context.Context, user auth.Identity, id string) (any, int, error) {
			saved, created, err := store.SaveActivity(ctx, user, id)
			return saved, creationStatus(created), err
		}))
	router.Delete("/api/activities/{activityId}/saved/me", activityActionHandler("activityId",
		func(ctx context.Context, user auth.Identity, id string) (any, int, error) {
			return removedLink(store.RemoveSavedActivity(ctx, user, id))
		}))
	router.Post("/api/courses/{courseId}/enrollment", activityActionHandler("courseId", enrollmentAction(store, true)))
	router.Delete("/api/courses/{courseId}/enrollment", activityActionHandler("courseId", enrollmentAction(store, false)))
	router.Get("/api/me/courses", activityActionHandler("",
		func(ctx context.Context, _ auth.Identity, _ string) (any, int, error) {
			courses, err := store.MyCourses(ctx)
			return courses, http.StatusOK, err
		}))
}

func removedLink(err error) (any, int, error) {
	return struct {
		OK bool `json:"ok"`
	}{true}, http.StatusOK, err
}

func enrollmentAction(store activityActions, enrolled bool) activityAction {
	return func(ctx context.Context, user auth.Identity, id string) (any, int, error) {
		return struct {
			CourseID string `json:"courseId"`
			Enrolled bool   `json:"enrolled"`
		}{id, enrolled}, http.StatusOK, store.SetEnrollment(ctx, user, id, enrolled)
	}
}

func creationStatus(created bool) int {
	if created {
		return http.StatusCreated
	}
	return http.StatusOK
}

func activityActionHandler(param string, action activityAction) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RawQuery != "" || hasRequestBody(r) {
			writeActivityActionError(w, errInvalidArgument)
			return
		}
		var id string
		if param != "" {
			var err error
			id, err = resourceID(r, param)
			if err != nil {
				writeActivityActionError(w, err)
				return
			}
		}

		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		body, status, err := action(ctx, auth.FromContext(ctx), id)
		if err != nil {
			writeActivityActionError(w, err)
			return
		}
		writeAPIJSON(w, status, body)
	}
}

func hasRequestBody(r *http.Request) bool {
	if r.ContentLength >= 0 {
		return r.ContentLength > 0
	}
	var firstByte [1]byte
	_, err := io.ReadFull(r.Body, firstByte[:])
	return err != io.EOF
}

func writeActivityActionError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, errInvalidArgument):
		writeAPIError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "Некорректный параметр запроса")
	case errors.Is(err, catalog.ErrNotFound):
		writeAPIError(w, http.StatusNotFound, "NOT_FOUND", "Карточка не найдена")
	case errors.Is(err, domain.ErrExternal):
		writeAPIError(w, http.StatusConflict, "EXTERNAL", "Регистрация у организатора")
	case errors.Is(err, domain.ErrRegistrationClosed):
		writeAPIError(w, http.StatusConflict, "REGISTRATION_CLOSED", "Приём заявок закрыт")
	case errors.Is(err, domain.ErrRegistrationFull):
		writeAPIError(w, http.StatusConflict, "REGISTRATION_FULL", "Свободных мест нет")
	case errors.Is(err, domain.ErrRegistrationDisabled):
		writeAPIError(w, http.StatusConflict, "REGISTRATION_DISABLED", "Прямая запись недоступна")
	case errors.Is(err, catalog.ErrEnrollmentClosed):
		writeAPIError(w, http.StatusConflict, "CLOSED", "Набор на курс закрыт")
	case errors.Is(err, catalog.ErrUnavailable):
		log.Printf("activity actions: %v", err)
		writeAPIError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "Личные действия временно недоступны")
	default:
		log.Printf("activity actions: %v", err)
		writeAPIError(w, http.StatusInternalServerError, "INTERNAL", "Не удалось выполнить действие")
	}
}
