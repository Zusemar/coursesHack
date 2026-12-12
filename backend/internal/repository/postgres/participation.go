package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ParticipationRepository struct {
	db *pgxpool.Pool
}

func NewParticipationRepository(db *pgxpool.Pool) *ParticipationRepository {
	return &ParticipationRepository{db: db}
}

func (r *ParticipationRepository) Register(ctx context.Context, user domain.Identity, id string) (domain.DirectRegistration, bool, error) {
	registration := domain.DirectRegistration{ActivityID: id}
	created := false
	err := withPublishedActivityLock(ctx, r.db, id, func(tx pgx.Tx, rules domain.DirectRegistrationRules) error {
		err := tx.QueryRow(ctx, `
			SELECT id::text, created_at FROM registrations
			WHERE user_id = $1 AND activity_id = $2
		`, user.ID, id).Scan(&registration.ID, &registration.CreatedAt)
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}

		if err := upsertUser(ctx, tx, user); err != nil {
			return err
		}

		// Use a fresh statement after taking the activity lock so concurrent
		// registrations committed while waiting for it count toward capacity.
		var registered int
		var lastStart *time.Time
		err = tx.QueryRow(ctx, `
			SELECT (SELECT count(*) FROM registrations WHERE activity_id = $1),
			       (SELECT max(starts_at) FROM activity_sessions WHERE activity_id = $1)
		`, id).Scan(&registered, &lastStart)
		if err != nil {
			return err
		}
		now := time.Now()
		if err := rules.CheckAvailability(now, lastStart != nil && lastStart.After(now), rules.SeatsLeft(registered)); err != nil {
			return err
		}
		created = true
		return tx.QueryRow(ctx, `
			INSERT INTO registrations (user_id, activity_id, created_at) VALUES ($1, $2, $3)
			RETURNING id::text, created_at
		`, user.ID, id, now).Scan(&registration.ID, &registration.CreatedAt)
	})
	return registration, created, participationError("change activity links", err)
}

func (r *ParticipationRepository) CancelRegistration(ctx context.Context, userID int64, id string) error {
	err := withPublishedActivityLock(ctx, r.db, id, func(tx pgx.Tx, _ domain.DirectRegistrationRules) error {
		_, err := tx.Exec(ctx, "DELETE FROM registrations WHERE user_id = $1 AND activity_id = $2", userID, id)
		return err
	})
	return participationError("change activity links", err)
}

func (r *ParticipationRepository) SaveActivity(ctx context.Context, user domain.Identity, id string) (domain.SavedActivity, bool, error) {
	saved := domain.SavedActivity{ActivityID: id}
	created := false
	err := withPublishedActivityLock(ctx, r.db, id, func(tx pgx.Tx, _ domain.DirectRegistrationRules) error {
		err := tx.QueryRow(ctx, `
			SELECT saved_at FROM saved_activities WHERE user_id = $1 AND activity_id = $2
		`, user.ID, id).Scan(&saved.SavedAt)
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if err := upsertUser(ctx, tx, user); err != nil {
			return err
		}
		created = true
		return tx.QueryRow(ctx, `
			INSERT INTO saved_activities (user_id, activity_id) VALUES ($1, $2) RETURNING saved_at
		`, user.ID, id).Scan(&saved.SavedAt)
	})
	return saved, created, participationError("change activity links", err)
}

func (r *ParticipationRepository) RemoveSavedActivity(ctx context.Context, userID int64, id string) error {
	err := withPublishedActivityLock(ctx, r.db, id, func(tx pgx.Tx, _ domain.DirectRegistrationRules) error {
		_, err := tx.Exec(ctx, "DELETE FROM saved_activities WHERE user_id = $1 AND activity_id = $2", userID, id)
		return err
	})
	return participationError("change activity links", err)
}

// withPublishedActivityLock serializes personal link mutations for one activity.
func withPublishedActivityLock(ctx context.Context, db *pgxpool.Pool, id string, change func(pgx.Tx, domain.DirectRegistrationRules) error) error {
	return pgx.BeginTxFunc(ctx, db, pgx.TxOptions{IsoLevel: pgx.ReadCommitted}, func(tx pgx.Tx) error {
		var published *time.Time
		var rules domain.DirectRegistrationRules
		err := tx.QueryRow(ctx, `
			SELECT published_at, external, registration_enabled, course_id IS NOT NULL, deadline_at, capacity
			FROM activities a
			WHERE a.id=$1 AND NOT EXISTS (
				SELECT 1 FROM external_imports x
				JOIN internship_lifecycle l USING(source,external_id)
				WHERE x.activity_id=a.id AND NOT internship_visible(l,now())
			) FOR NO KEY UPDATE
		`, id).Scan(&published, &rules.External, &rules.Enabled, &rules.CourseLesson, &rules.Deadline, &rules.Capacity)
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && (published == nil || published.After(time.Now()))) {
			return domain.ErrResourceNotFound
		}
		if err != nil {
			return err
		}
		return change(tx, rules)
	})
}

func (r *ParticipationRepository) SetEnrollment(ctx context.Context, user domain.Identity, id string, enroll bool) error {
	err := pgx.BeginTxFunc(ctx, r.db, pgx.TxOptions{IsoLevel: pgx.ReadCommitted}, func(tx pgx.Tx) error {
		var published *time.Time
		var open bool
		err := tx.QueryRow(ctx, `
			SELECT published_at, enrollment_open FROM courses WHERE id = $1 FOR NO KEY UPDATE
		`, id).Scan(&published, &open)
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && (published == nil || published.After(time.Now()))) {
			return domain.ErrResourceNotFound
		}
		if err != nil {
			return err
		}
		if !enroll {
			_, err := tx.Exec(ctx, "DELETE FROM course_enrollments WHERE user_id = $1 AND course_id = $2", user.ID, id)
			return err
		}
		var enrolled bool
		err = tx.QueryRow(ctx, `
			SELECT EXISTS (SELECT 1 FROM course_enrollments WHERE user_id = $1 AND course_id = $2)
		`, user.ID, id).Scan(&enrolled)
		if err != nil || enrolled {
			return err
		}
		if !open {
			return domain.ErrEnrollmentClosed
		}
		if err := upsertUser(ctx, tx, user); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, "INSERT INTO course_enrollments (user_id, course_id) VALUES ($1, $2)", user.ID, id)
		return err
	})
	return participationError("change course enrollment", err)
}
