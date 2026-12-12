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
	"github.com/Zusemar/coursesHack/backend/internal/service"
	"github.com/go-chi/chi/v5"
)

type participationActions interface {
	Register(context.Context, domain.ProfileIdentity, string) (service.RegistrationConfirmation, bool, error)
	CancelRegistration(context.Context, int64, string) error
	SaveActivity(context.Context, domain.ProfileIdentity, string) (domain.SavedActivity, bool, error)
	RemoveSavedActivity(context.Context, int64, string) error
	SetEnrollment(context.Context, domain.ProfileIdentity, string, bool) (service.CourseEnrollment, error)
}

type myCoursesReader interface {
	MyCourses(context.Context) ([]catalog.MyCourse, error)
}

type activityAction func(context.Context, auth.Identity, string) (body any, status int, err error)

func mountActivityActions(router chi.Router, participation participationActions, courses myCoursesReader) {
	router.Post("/api/activities/{activityId}/registrations", activityActionHandler("activityId",
		func(ctx context.Context, user auth.Identity, id string) (any, int, error) {
			record, created, err := participation.Register(ctx, domain.ProfileIdentity(user), id)
			return registrationResponse{
				ID: record.ID, ActivityID: record.ActivityID, Status: record.Status, CreatedAt: record.CreatedAt,
			}, creationStatus(created), err
		}))
	router.Delete("/api/activities/{activityId}/registrations/me", activityActionHandler("activityId",
		func(ctx context.Context, user auth.Identity, id string) (any, int, error) {
			return removedLink(participation.CancelRegistration(ctx, user.ID, id))
		}))
	router.Put("/api/activities/{activityId}/saved/me", activityActionHandler("activityId",
		func(ctx context.Context, user auth.Identity, id string) (any, int, error) {
			saved, created, err := participation.SaveActivity(ctx, domain.ProfileIdentity(user), id)
			return savedActivityResponse{ActivityID: saved.ActivityID, SavedAt: saved.SavedAt}, creationStatus(created), err
		}))
	router.Delete("/api/activities/{activityId}/saved/me", activityActionHandler("activityId",
		func(ctx context.Context, user auth.Identity, id string) (any, int, error) {
			return removedLink(participation.RemoveSavedActivity(ctx, user.ID, id))
		}))
	router.Post("/api/courses/{courseId}/enrollment", activityActionHandler("courseId", enrollmentAction(participation, true)))
	router.Delete("/api/courses/{courseId}/enrollment", activityActionHandler("courseId", enrollmentAction(participation, false)))
	router.Get("/api/me/courses", activityActionHandler("",
		func(ctx context.Context, _ auth.Identity, _ string) (any, int, error) {
			result, err := courses.MyCourses(ctx)
			return myCourseResponses(result), http.StatusOK, err
		}))
}

func removedLink(err error) (any, int, error) {
	return removedLinkResponse{OK: true}, http.StatusOK, err
}

func enrollmentAction(participation participationActions, enrolled bool) activityAction {
	return func(ctx context.Context, user auth.Identity, id string) (any, int, error) {
		result, err := participation.SetEnrollment(ctx, domain.ProfileIdentity(user), id, enrolled)
		return enrollmentResponse{CourseID: result.CourseID, Enrolled: result.Enrolled}, http.StatusOK, err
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
	case errors.Is(err, domain.ErrResourceNotFound):
		writeAPIError(w, http.StatusNotFound, "NOT_FOUND", "Карточка не найдена")
	case errors.Is(err, domain.ErrExternal):
		writeAPIError(w, http.StatusConflict, "EXTERNAL", "Регистрация у организатора")
	case errors.Is(err, domain.ErrRegistrationClosed):
		writeAPIError(w, http.StatusConflict, "REGISTRATION_CLOSED", "Приём заявок закрыт")
	case errors.Is(err, domain.ErrRegistrationFull):
		writeAPIError(w, http.StatusConflict, "REGISTRATION_FULL", "Свободных мест нет")
	case errors.Is(err, domain.ErrRegistrationDisabled):
		writeAPIError(w, http.StatusConflict, "REGISTRATION_DISABLED", "Прямая запись недоступна")
	case errors.Is(err, domain.ErrEnrollmentClosed):
		writeAPIError(w, http.StatusConflict, "CLOSED", "Набор на курс закрыт")
	case errors.Is(err, service.ErrParticipationUnavailable), errors.Is(err, catalog.ErrUnavailable):
		log.Printf("activity actions: %v", err)
		writeAPIError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "Личные действия временно недоступны")
	default:
		log.Printf("activity actions: %v", err)
		writeAPIError(w, http.StatusInternalServerError, "INTERNAL", "Не удалось выполнить действие")
	}
}
