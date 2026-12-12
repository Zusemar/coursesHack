package catalog

import (
	"context"
	"errors"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/auth"
	"github.com/Zusemar/coursesHack/backend/internal/domain"
	"github.com/Zusemar/coursesHack/backend/internal/repository/postgres"
	"github.com/jackc/pgx/v5"
)

var (
	ErrExternal             = errors.New("external activity")
	ErrRegistrationDisabled = errors.New("direct registration disabled")
	ErrRegistrationClosed   = errors.New("registration closed")
	ErrRegistrationFull     = errors.New("registration full")
	ErrEnrollmentClosed     = errors.New("enrollment closed")
)

type registrationRules struct {
	external, enabled, courseLesson bool
	deadline                        *time.Time
	capacity                        *int
}

func (r registrationRules) seatsLeft(registered int) *int {
	if r.capacity == nil || r.external || r.courseLesson {
		return nil
	}
	left := max(0, *r.capacity-registered)
	return &left
}

func (r registrationRules) unavailable(now time.Time, futureSession bool, seatsLeft *int) error {
	switch {
	case r.external:
		return ErrExternal
	case !r.enabled || r.courseLesson:
		return ErrRegistrationDisabled
	case !futureSession || (r.deadline != nil && !r.deadline.After(now)):
		return ErrRegistrationClosed
	case seatsLeft != nil && *seatsLeft == 0:
		return ErrRegistrationFull
	default:
		return nil
	}
}

func (r registrationRules) state(now time.Time, futureSession bool, seatsLeft *int) string {
	switch r.unavailable(now, futureSession, seatsLeft) {
	case ErrExternal:
		return "external"
	case ErrRegistrationDisabled:
		return "disabled"
	case ErrRegistrationClosed:
		return "closed"
	case ErrRegistrationFull:
		return "full"
	default:
		return "open"
	}
}

func (s *Store) Register(ctx context.Context, user auth.Identity, id string) (Registration, bool, error) {
	registration := Registration{ActivityID: id, Status: "confirmed"}
	created := false
	err := s.withActivity(ctx, id, func(tx pgx.Tx, rules registrationRules) error {
		err := tx.QueryRow(ctx, `
			SELECT id::text, created_at FROM registrations
			WHERE user_id = $1 AND activity_id = $2
		`, user.ID, id).Scan(&registration.ID, &registration.CreatedAt)
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}

		if err := postgres.UpsertUser(ctx, tx, domain.ProfileIdentity(user)); err != nil {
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
		if err := rules.unavailable(now, lastStart != nil && lastStart.After(now), rules.seatsLeft(registered)); err != nil {
			return err
		}
		created = true
		return tx.QueryRow(ctx, `
			INSERT INTO registrations (user_id, activity_id, created_at) VALUES ($1, $2, $3)
			RETURNING id::text, created_at
		`, user.ID, id, now).Scan(&registration.ID, &registration.CreatedAt)
	})
	registration.CreatedAt = registration.CreatedAt.UTC()
	return registration, created, err
}

func (s *Store) CancelRegistration(ctx context.Context, user auth.Identity, id string) error {
	return s.withActivity(ctx, id, func(tx pgx.Tx, _ registrationRules) error {
		_, err := tx.Exec(ctx, "DELETE FROM registrations WHERE user_id = $1 AND activity_id = $2", user.ID, id)
		return err
	})
}

func (s *Store) SaveActivity(ctx context.Context, user auth.Identity, id string) (SavedActivity, bool, error) {
	saved := SavedActivity{ActivityID: id}
	created := false
	err := s.withActivity(ctx, id, func(tx pgx.Tx, _ registrationRules) error {
		err := tx.QueryRow(ctx, `
			SELECT saved_at FROM saved_activities WHERE user_id = $1 AND activity_id = $2
		`, user.ID, id).Scan(&saved.SavedAt)
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if err := postgres.UpsertUser(ctx, tx, domain.ProfileIdentity(user)); err != nil {
			return err
		}
		created = true
		return tx.QueryRow(ctx, `
			INSERT INTO saved_activities (user_id, activity_id) VALUES ($1, $2) RETURNING saved_at
		`, user.ID, id).Scan(&saved.SavedAt)
	})
	saved.SavedAt = saved.SavedAt.UTC()
	return saved, created, err
}

func (s *Store) RemoveSavedActivity(ctx context.Context, user auth.Identity, id string) error {
	return s.withActivity(ctx, id, func(tx pgx.Tx, _ registrationRules) error {
		_, err := tx.Exec(ctx, "DELETE FROM saved_activities WHERE user_id = $1 AND activity_id = $2", user.ID, id)
		return err
	})
}

// Mutations for a card take the same row lock before reading or changing links.
func (s *Store) withActivity(ctx context.Context, id string, change func(pgx.Tx, registrationRules) error) error {
	err := pgx.BeginTxFunc(ctx, s.db, pgx.TxOptions{IsoLevel: pgx.ReadCommitted}, func(tx pgx.Tx) error {
		var published *time.Time
		var rules registrationRules
		err := tx.QueryRow(ctx, `
			SELECT published_at, external, registration_enabled, course_id IS NOT NULL, deadline_at, capacity
			FROM activities WHERE id = $1 FOR NO KEY UPDATE
		`, id).Scan(&published, &rules.external, &rules.enabled, &rules.courseLesson, &rules.deadline, &rules.capacity)
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && (published == nil || published.After(time.Now()))) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		return change(tx, rules)
	})
	if err != nil {
		return databaseError("change activity links", err)
	}
	return nil
}

func (s *Store) SetEnrollment(ctx context.Context, user auth.Identity, id string, enroll bool) error {
	err := pgx.BeginTxFunc(ctx, s.db, pgx.TxOptions{IsoLevel: pgx.ReadCommitted}, func(tx pgx.Tx) error {
		var published *time.Time
		var open bool
		err := tx.QueryRow(ctx, `
			SELECT published_at, enrollment_open FROM courses WHERE id = $1 FOR NO KEY UPDATE
		`, id).Scan(&published, &open)
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && (published == nil || published.After(time.Now()))) {
			return ErrNotFound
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
			return ErrEnrollmentClosed
		}
		if err := postgres.UpsertUser(ctx, tx, domain.ProfileIdentity(user)); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, "INSERT INTO course_enrollments (user_id, course_id) VALUES ($1, $2)", user.ID, id)
		return err
	})
	if err != nil {
		return databaseError("change course enrollment", err)
	}
	return nil
}
