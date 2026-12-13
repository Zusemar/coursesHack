package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
	"github.com/go-chi/chi/v5"
)

type homeworkResponse struct {
	ID          string              `json:"id"`
	Title       string              `json:"title"`
	Description string              `json:"description"`
	CourseID    string              `json:"courseId"`
	Course      courseRefResponse   `json:"course"`
	IsDemo      bool                `json:"isDemo"`
	Enrolled    bool                `json:"enrolled"`
	Deadline    *time.Time          `json:"deadline"`
	Status      string              `json:"status"`
	Submission  *submissionResponse `json:"submission"`
}

type submissionResponse struct {
	Status      string    `json:"status"`
	Answer      string    `json:"answer"`
	SubmittedAt time.Time `json:"submittedAt"`
	Grade       *string   `json:"grade"`
	Feedback    *string   `json:"feedback"`
}

func toHomeworkResponse(h domain.Homework) homeworkResponse {
	out := homeworkResponse{ID: h.ID, Title: h.Title, Description: h.Description, CourseID: h.Course.ID,
		Course: courseRefResponse(h.Course), IsDemo: h.IsDemo, Enrolled: h.Enrolled, Deadline: h.Deadline, Status: h.Status(time.Now())}
	if s := h.Submission; s != nil {
		out.Submission = &submissionResponse{Status: out.Status, Answer: s.Answer, SubmittedAt: s.SubmittedAt, Grade: s.Grade, Feedback: s.Feedback}
	}
	return out
}

type homeworkActions interface {
	Homework(context.Context, int64, string) (domain.Homework, error)
	SubmitHomework(context.Context, int64, string, string) (domain.Homework, error)
}

func WithHomework(s homeworkActions) Module {
	return func(public, personal chi.Router) {
		public.Get("/api/homeworks/{id}", catalogHandler(func(ctx context.Context, r *http.Request, q url.Values) (any, error) {
			id, err := resourceID(r, "id")
			if err != nil || len(q) > 0 || hasRequestBody(r) {
				return nil, errInvalidArgument
			}
			h, err := s.Homework(ctx, requestIdentity(ctx).ID, id)
			return toHomeworkResponse(h), err
		}))
		personal.Post("/api/homeworks/{id}/submissions", func(w http.ResponseWriter, r *http.Request) {
			id, err := resourceID(r, "id")
			if err != nil {
				writeAPIError(w, 400, "INVALID_ARGUMENT", "Некорректный идентификатор задания")
				return
			}
			var body struct {
				Answer string `json:"answer"`
			}
			if !decodeRequestBody(w, r, &body) {
				return
			}
			ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
			defer cancel()
			h, err := s.SubmitHomework(ctx, requestIdentity(ctx).ID, id, body.Answer)
			switch {
			case err == nil:
				writeAPIJSON(w, http.StatusOK, toHomeworkResponse(h))
			case errors.Is(err, domain.ErrInvalidAnswer):
				writeAPIError(w, 400, "INVALID_ARGUMENT", "Введите ответ длиной от 1 до 4000 символов")
			case errors.Is(err, domain.ErrResourceNotFound):
				writeAPIError(w, 404, "NOT_FOUND", "Задание не найдено")
			case errors.Is(err, domain.ErrNotEnrolled):
				writeAPIError(w, 403, "NOT_ENROLLED", "Сначала запишитесь на курс")
			case errors.Is(err, domain.ErrAlreadyGraded):
				writeAPIError(w, 409, "GRADED", "Ответ уже оценён")
			default:
				writeAPIError(w, 503, "UNAVAILABLE", "Не удалось сохранить ответ")
			}
		})
	}
}
