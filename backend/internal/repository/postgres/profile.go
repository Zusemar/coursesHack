package postgres

import (
	"context"
	"errors"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ProfileRepository struct {
	pool *pgxpool.Pool
}

func NewProfileRepository(pool *pgxpool.Pool) *ProfileRepository {
	return &ProfileRepository{pool: pool}
}

func (s *ProfileRepository) Me(ctx context.Context, identity domain.Identity) (domain.Profile, error) {
	return s.updateProfile(ctx, identity, nil)
}

func (s *ProfileRepository) updateProfile(ctx context.Context, identity domain.Identity, update func(pgx.Tx) error) (domain.Profile, error) {
	user := domain.Profile{ID: identity.ID}
	var institute domain.Institute
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := upsertUser(ctx, tx, identity); err != nil {
			return err
		}
		if update != nil {
			if err := update(tx); err != nil {
				return err
			}
		}
		return tx.QueryRow(ctx, `
			SELECT first_name, last_name, onboarding_step, from_misis, university, academic_group,
    COALESCE(i.id, ''), COALESCE(i.short, ''), COALESCE(i.title, ''), `+interestLabels+`
   FROM users LEFT JOIN institutes i ON i.id = users.institute_id
   WHERE telegram_id = $1
		`, identity.ID).Scan(&user.FirstName, &user.LastName, &user.OnboardingStep,
			&user.Education.FromMisis, &user.Education.University, &user.Education.Group,
			&institute.ID, &institute.Short, &institute.Title, &user.Interests)
	})
	if err != nil {
		return domain.Profile{}, profileError(err)
	}
	if institute.ID != "" {
		user.Education.Institute = &institute
	}
	return user, nil
}

func (s *ProfileRepository) Institutes(ctx context.Context) ([]domain.Institute, error) {
	rows, err := s.pool.Query(ctx, "SELECT id, short, title FROM institutes ORDER BY sort_order")
	if err != nil {
		return nil, profileError(err)
	}
	institutes, err := pgx.CollectRows(rows, pgx.RowToStructByPos[domain.Institute])
	return institutes, profileError(err)
}

func (s *ProfileRepository) AdvanceOnboarding(ctx context.Context, identity domain.Identity, labels []string) (domain.Profile, error) {
	return s.updateProfile(ctx, identity, func(tx pgx.Tx) error {
		updated, err := tx.Exec(ctx, `
   UPDATE users SET onboarding_step = 'interests'
   WHERE telegram_id = $1 AND onboarding_step <> 'done'
  `, identity.ID)
		if err != nil || updated.RowsAffected() == 0 || labels == nil {
			return err
		}
		_, err = replaceInterests(ctx, tx, identity.ID, labels)
		return err
	})
}

func (s *ProfileRepository) CompleteOnboarding(ctx context.Context, identity domain.Identity, labels []string, education *domain.EducationUpdate) (domain.Profile, error) {
	return s.updateProfile(ctx, identity, func(tx pgx.Tx) error {
		updated, err := tx.Exec(ctx, `
   UPDATE users SET onboarding_step = 'done'
   WHERE telegram_id = $1 AND onboarding_step <> 'done'
  `, identity.ID)
		if err != nil || updated.RowsAffected() == 0 || education == nil {
			return err
		}
		if err := updateEducation(ctx, tx, identity.ID, *education); err != nil {
			return err
		}
		_, err = replaceInterests(ctx, tx, identity.ID, labels)
		return err
	})
}

func (s *ProfileRepository) SetEducation(ctx context.Context, identity domain.Identity, education domain.EducationUpdate) (domain.Profile, error) {
	return s.updateProfile(ctx, identity, func(tx pgx.Tx) error {
		return updateEducation(ctx, tx, identity.ID, education)
	})
}

func updateEducation(ctx context.Context, tx pgx.Tx, userID int64, education domain.EducationUpdate) error {
	_, err := tx.Exec(ctx, `
  UPDATE users SET from_misis = $2, university = $3,
   institute_id = NULLIF(COALESCE($4, institute_id), ''),
   academic_group = COALESCE($5, academic_group)
  WHERE telegram_id = $1
 `, userID, education.FromMisis, education.University, education.InstituteID, education.Group)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" && pgErr.ConstraintName == "users_institute_fk" {
		return domain.ErrUnknownInstitute
	}
	return err
}

const interestLabels = `ARRAY(
	SELECT o.label
	FROM user_interests i JOIN interest_options o ON o.id = i.interest_id
	WHERE i.user_id = $1
	ORDER BY o.sort_order, o.id
)`

// readInterests returns the profile's selected topics and skills. An identity
// that has yet to create a profile has an empty selection.
func readInterests(ctx context.Context, tx pgx.Tx, userID int64) ([]string, error) {
	var labels []string
	err := tx.QueryRow(ctx, "SELECT "+interestLabels, userID).Scan(&labels)
	return labels, err
}

func (s *ProfileRepository) Options(ctx context.Context) ([]string, error) {
	var labels []string
	err := s.pool.QueryRow(ctx, `
		SELECT ARRAY(SELECT label FROM interest_options ORDER BY sort_order, id)
	`).Scan(&labels)
	return labels, profileError(err)
}

func (s *ProfileRepository) SetInterests(ctx context.Context, identity domain.Identity, labels []string) ([]string, error) {
	var saved []string
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		// The upsert locks the user row, serializing concurrent replacements.
		if err := upsertUser(ctx, tx, identity); err != nil {
			return err
		}
		var err error
		saved, err = replaceInterests(ctx, tx, identity.ID, labels)
		return err
	})
	if err != nil {
		return nil, profileError(err)
	}
	return saved, nil
}

// The caller must hold the user row lock.
func replaceInterests(ctx context.Context, tx pgx.Tx, userID int64, labels []string) ([]string, error) {
	distinct := make(map[string]struct{}, len(labels))
	for _, label := range labels {
		distinct[label] = struct{}{}
	}
	rows, err := tx.Query(ctx, `
		SELECT id, label FROM interest_options WHERE label = ANY($1::text[])
		ORDER BY sort_order, id
	`, labels)
	if err != nil {
		return nil, err
	}
	options, err := pgx.CollectRows(rows, pgx.RowToStructByPos[struct{ ID, Label string }])
	if err != nil {
		return nil, err
	}
	if len(options) != len(distinct) {
		return nil, domain.ErrUnknownInterest
	}

	ids := make([]string, 0, len(options))
	saved := make([]string, 0, len(options))
	for _, option := range options {
		ids, saved = append(ids, option.ID), append(saved, option.Label)
	}
	if _, err := tx.Exec(ctx, "DELETE FROM user_interests WHERE user_id = $1", userID); err != nil {
		return nil, err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO user_interests (user_id, interest_id)
		SELECT $1, id FROM unnest($2::text[]) AS options(id)
	`, userID, ids)
	return saved, err
}

// upsertUser stores the verified Telegram identity in the caller's transaction.
func upsertUser(ctx context.Context, tx pgx.Tx, user domain.Identity) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO users (telegram_id, first_name, last_name, telegram_auth_date)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (telegram_id) DO UPDATE
		SET first_name = EXCLUDED.first_name, last_name = EXCLUDED.last_name,
		    telegram_auth_date = EXCLUDED.telegram_auth_date
		WHERE EXCLUDED.telegram_auth_date >= users.telegram_auth_date
		  AND (users.first_name, users.last_name, users.telegram_auth_date)
		      IS DISTINCT FROM (EXCLUDED.first_name, EXCLUDED.last_name, EXCLUDED.telegram_auth_date)
	`, user.ID, user.FirstName, user.LastName, user.AuthDate)
	return err
}
