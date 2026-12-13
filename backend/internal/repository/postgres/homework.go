package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
	"github.com/Zusemar/coursesHack/backend/internal/service"
	"github.com/jackc/pgx/v5"
)

// Only join the viewer's answer while they are enrolled. Leaving a course
// preserves the submission for a possible later re-enrollment.
const homeworkSelect = `
 SELECT h.id, h.title, h.description, c.id, c.title, c.is_demo, h.deadline_at,
        e.user_id IS NOT NULL, s.answer, s.submitted_at, s.grade, s.feedback
 FROM homeworks h
 JOIN courses c ON c.id=h.course_id AND c.published_at <= now()
 LEFT JOIN course_enrollments e ON e.course_id=c.id AND e.user_id=$1
 LEFT JOIN homework_submissions s ON s.homework_id=h.id AND s.user_id=e.user_id
 WHERE `

func scanHomework(row pgx.Row) (domain.Homework, error) {
	var h domain.Homework
	var answer *string
	var submitted *time.Time
	var grade, feedback *string
	err := row.Scan(&h.ID, &h.Title, &h.Description, &h.Course.ID, &h.Course.Title, &h.IsDemo, &h.Deadline, &h.Enrolled, &answer, &submitted, &grade, &feedback)
	if errors.Is(err, pgx.ErrNoRows) {
		return h, domain.ErrResourceNotFound
	}
	if err != nil {
		return h, fmt.Errorf("%w: %v", service.ErrCatalogUnavailable, err)
	}
	if answer != nil {
		h.Submission = &domain.Submission{Answer: *answer, SubmittedAt: *submitted, Grade: grade, Feedback: feedback}
	}
	return h, nil
}

func (r *CatalogRepository) LoadHomework(ctx context.Context, uid int64, id string) (domain.Homework, error) {
	return scanHomework(r.db.QueryRow(ctx, homeworkSelect+"h.id=$2", uid, id))
}

func (r *CatalogRepository) CourseHomework(ctx context.Context, uid int64, course string) ([]domain.Homework, error) {
	return r.homeworks(ctx, homeworkSelect+"c.id=$2", uid, course)
}

func (r *CatalogRepository) OpenHomework(ctx context.Context, uid int64) ([]domain.Homework, error) {
	return r.homeworks(ctx, homeworkSelect+`e.user_id IS NOT NULL AND s.user_id IS NULL
 AND (h.deadline_at IS NULL OR h.deadline_at >= now())`, uid)
}

func (r *CatalogRepository) homeworks(ctx context.Context, query string, args ...any) ([]domain.Homework, error) {
	rows, err := r.db.Query(ctx, query+" ORDER BY h.deadline_at NULLS LAST, h.id", args...)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", service.ErrCatalogUnavailable, err)
	}
	defer rows.Close()
	result := []domain.Homework{}
	for rows.Next() {
		h, err := scanHomework(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, h)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%w: %v", service.ErrCatalogUnavailable, err)
	}
	return result, nil
}

func (r *CatalogRepository) SaveSubmission(ctx context.Context, uid int64, id, answer string) (domain.Homework, error) {
	var empty domain.Homework
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return empty, fmt.Errorf("%w: %v", service.ErrCatalogUnavailable, err)
	}
	defer tx.Rollback(ctx)

	// Serialize submission with cancellation and keep the published course stable.
	h, err := scanHomework(tx.QueryRow(ctx, homeworkSelect+"h.id=$2 FOR SHARE OF c,h", uid, id))
	if err != nil {
		return empty, err
	}
	lock, err := tx.Exec(ctx, `SELECT 1 FROM course_enrollments WHERE user_id=$1 AND course_id=$2 FOR UPDATE`, uid, h.Course.ID)
	if err != nil {
		return empty, fmt.Errorf("%w: %v", service.ErrCatalogUnavailable, err)
	}
	if !h.Enrolled || lock.RowsAffected() != 1 {
		return empty, domain.ErrNotEnrolled
	}

	var submitted time.Time
	err = tx.QueryRow(ctx, `INSERT INTO homework_submissions (homework_id,user_id,answer)
 VALUES ($1,$2,$3)
 ON CONFLICT (homework_id,user_id) DO UPDATE SET answer=excluded.answer,submitted_at=now(),feedback=NULL
 WHERE homework_submissions.grade IS NULL RETURNING submitted_at`, id, uid, answer).Scan(&submitted)
	if errors.Is(err, pgx.ErrNoRows) {
		return empty, domain.ErrAlreadyGraded
	}
	if err != nil {
		return empty, fmt.Errorf("%w: %v", service.ErrCatalogUnavailable, err)
	}
	if err = tx.Commit(ctx); err != nil {
		return empty, fmt.Errorf("%w: %v", service.ErrCatalogUnavailable, err)
	}
	h.Submission = &domain.Submission{Answer: answer, SubmittedAt: submitted}
	return h, nil
}
