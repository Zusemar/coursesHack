package profile

import (
	"context"
	"errors"
	"strconv"

	"github.com/Zusemar/coursesHack/backend/internal/auth"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrUnknownInterest = errors.New("unknown interest")

type User struct {
	ID             string   `json:"id"`
	FirstName      string   `json:"firstName"`
	LastName       string   `json:"lastName"`
	Role           string   `json:"role"`
	Interests      []string `json:"interests"`
	Onboarded      bool     `json:"onboarded"`
	OnboardingStep string   `json:"onboardingStep"`
	Education
}

type Education struct {
	FromMisis  bool   `json:"fromMisis"`
	University string `json:"university"`
}

type Store struct {
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s *Store) Me(ctx context.Context, identity auth.Identity) (User, error) {
	return s.updateProfile(ctx, identity, nil)
}

func (s *Store) updateProfile(ctx context.Context, identity auth.Identity, update func(pgx.Tx) error) (User, error) {
	var user User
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
			&user.FromMisis, &user.University, &user.Interests)
	})
	if err != nil {
		return User{}, err
	}
	user.ID = strconv.FormatInt(identity.ID, 10)
	user.Onboarded = user.OnboardingStep == "done"
	user.Role = "Участник ITAM"
	if !user.FromMisis {
		university := user.University
		if university == "" {
			university = "Студент другого вуза"
		}
		user.Role = university + " · участник ITAM"
	}
	return user, nil
}

func (s *Store) StartOnboardingInterests(ctx context.Context, identity auth.Identity) (User, error) {
	return s.updateProfile(ctx, identity, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			UPDATE users SET onboarding_step = 'interests'
			WHERE telegram_id = $1 AND onboarding_step = 'welcome'
		`, identity.ID)
		return err
	})
}

func (s *Store) CompleteOnboarding(ctx context.Context, identity auth.Identity, labels []string, education Education) (User, error) {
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

func (s *Store) SetEducation(ctx context.Context, identity auth.Identity, education Education) (User, error) {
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

func (s *Store) Options(ctx context.Context) ([]string, error) {
	var labels []string
	err := s.pool.QueryRow(ctx, `
		SELECT ARRAY(SELECT label FROM interest_options ORDER BY sort_order, id)
	`).Scan(&labels)
	return labels, err
}

func (s *Store) SetInterests(ctx context.Context, identity auth.Identity, labels []string) ([]string, error) {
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
		return nil, err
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
		return nil, ErrUnknownInterest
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
func UpsertUser(ctx context.Context, tx pgx.Tx, user auth.Identity) error {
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
