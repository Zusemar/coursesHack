package postgres

import (
	"context"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ProfileRepository struct {
	pool *pgxpool.Pool
}

func NewProfileRepository(pool *pgxpool.Pool) *ProfileRepository {
	return &ProfileRepository{pool: pool}
}

func (s *ProfileRepository) Me(ctx context.Context, identity domain.ProfileIdentity) (domain.Profile, error) {
	return s.updateProfile(ctx, identity, nil)
}

func (s *ProfileRepository) updateProfile(ctx context.Context, identity domain.ProfileIdentity, update func(pgx.Tx) error) (domain.Profile, error) {
	user := domain.Profile{ID: identity.ID}
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := UpsertUser(ctx, tx, identity); err != nil {
			return err
		}
		if update != nil {
			if err := update(tx); err != nil {
				return err
			}
		}
		return tx.QueryRow(ctx, `
			SELECT first_name, last_name, onboarding_step, from_misis, university, `+interestLabels+`
			FROM users WHERE telegram_id = $1
		`, identity.ID).Scan(&user.FirstName, &user.LastName, &user.OnboardingStep,
			&user.Education.FromMisis, &user.Education.University, &user.Interests)
	})
	if err != nil {
		return domain.Profile{}, profileError(err)
	}
	return user, nil
}

func (s *ProfileRepository) StartOnboardingInterests(ctx context.Context, identity domain.ProfileIdentity) (domain.Profile, error) {
	return s.updateProfile(ctx, identity, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			UPDATE users SET onboarding_step = 'interests'
			WHERE telegram_id = $1 AND onboarding_step = 'welcome'
		`, identity.ID)
		return err
	})
}

func (s *ProfileRepository) CompleteOnboarding(ctx context.Context, identity domain.ProfileIdentity, labels []string, education domain.Education) (domain.Profile, error) {
	return s.updateProfile(ctx, identity, func(tx pgx.Tx) error {
		updated, err := tx.Exec(ctx, `
			UPDATE users SET onboarding_step = 'done', from_misis = $2, university = $3
			WHERE telegram_id = $1 AND onboarding_step <> 'done'
		`, identity.ID, education.FromMisis, education.University)
		if err != nil || updated.RowsAffected() == 0 {
			return err
		}
		_, err = replaceInterests(ctx, tx, identity.ID, labels)
		return err
	})
}

func (s *ProfileRepository) SetEducation(ctx context.Context, identity domain.ProfileIdentity, education domain.Education) (domain.Profile, error) {
	return s.updateProfile(ctx, identity, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			UPDATE users SET from_misis = $2, university = $3
			WHERE telegram_id = $1 AND (from_misis, university) IS DISTINCT FROM ($2, $3)
		`, identity.ID, education.FromMisis, education.University)
		return err
	})
}

const interestLabels = `ARRAY(
	SELECT o.label
	FROM user_interests i JOIN interest_options o ON o.id = i.interest_id
	WHERE i.user_id = $1
	ORDER BY o.sort_order, o.id
)`

// ReadInterests returns the profile's selected topics and skills. An identity
// that has yet to create a profile has an empty selection.
func ReadInterests(ctx context.Context, db interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, userID int64) ([]string, error) {
	var labels []string
	err := db.QueryRow(ctx, "SELECT "+interestLabels, userID).Scan(&labels)
	return labels, err
}

func (s *ProfileRepository) Options(ctx context.Context) ([]string, error) {
	var labels []string
	err := s.pool.QueryRow(ctx, `
		SELECT ARRAY(SELECT label FROM interest_options ORDER BY sort_order, id)
	`).Scan(&labels)
	return labels, profileError(err)
}

func (s *ProfileRepository) SetInterests(ctx context.Context, identity domain.ProfileIdentity, labels []string) ([]string, error) {
	var saved []string
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		// The upsert locks the user row, serializing concurrent replacements.
		if err := UpsertUser(ctx, tx, identity); err != nil {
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

// UpsertUser stores the verified Telegram identity in the caller's transaction.
func UpsertUser(ctx context.Context, tx pgx.Tx, user domain.ProfileIdentity) error {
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
