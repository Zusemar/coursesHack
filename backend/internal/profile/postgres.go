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
	ID        string   `json:"id"`
	FirstName string   `json:"firstName"`
	LastName  string   `json:"lastName"`
	Role      string   `json:"role"`
	Interests []string `json:"interests"`
}

type Store struct {
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s *Store) Me(ctx context.Context, identity auth.Identity) (User, error) {
	user := User{ID: strconv.FormatInt(identity.ID, 10), Role: "Участник ITAM"}
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := UpsertUser(ctx, tx, identity); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `
			SELECT first_name, last_name, `+interestLabels+`
			FROM users WHERE telegram_id = $1
		`, identity.ID).Scan(&user.FirstName, &user.LastName, &user.Interests)
	})
	if err != nil {
		return User{}, err
	}
	return user, nil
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
	ids := make([]string, 0, len(labels))
	saved := make([]string, 0, len(labels))
	distinct := make(map[string]struct{}, len(labels))
	for _, label := range labels {
		distinct[label] = struct{}{}
	}

	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		// The upsert locks the user row, serializing concurrent replacements.
		if err := UpsertUser(ctx, tx, identity); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `
			SELECT id, label FROM interest_options WHERE label = ANY($1::text[])
			ORDER BY sort_order, id
		`, labels)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, label string
			if err := rows.Scan(&id, &label); err != nil {
				return err
			}
			ids, saved = append(ids, id), append(saved, label)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		if len(ids) != len(distinct) {
			return ErrUnknownInterest
		}
		if _, err := tx.Exec(ctx, "DELETE FROM user_interests WHERE user_id = $1", identity.ID); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO user_interests (user_id, interest_id)
			SELECT $1, id FROM unnest($2::text[]) AS options(id)
		`, identity.ID, ids)
		return err
	})
	if err != nil {
		return nil, err
	}
	return saved, nil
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
