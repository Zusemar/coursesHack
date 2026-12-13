package postgres

import (
	"context"
	"errors"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
	"github.com/Zusemar/coursesHack/backend/internal/service"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CreditRepository struct {
	db *pgxpool.Pool
}

func NewCreditRepository(db *pgxpool.Pool) *CreditRepository {
	return &CreditRepository{db: db}
}

func creditError(operation string, err error) error {
	return operationError(operation, err, service.ErrCreditsUnavailable)
}

const creditColumns = `id::text, type, competition, result, contribution, proofs, semester, status, comment, created_at, updated_at, submitted_at`

func scanCredit(row pgx.Row) (service.CreditApplication, error) {
	var a service.CreditApplication
	err := row.Scan(&a.ID, &a.Type, &a.Competition, &a.Result, &a.Contribution, &a.Proofs,
		&a.Semester, &a.Status, &a.Comment, &a.CreatedAt, &a.UpdatedAt, &a.SubmittedAt)
	return a, err
}

func (r *CreditRepository) CreditOptions(ctx context.Context, userID int64) (service.CreditOptions, error) {
	var options service.CreditOptions
	rows, err := r.db.Query(ctx, "SELECT id, title, hint FROM credit_types ORDER BY position")
	if err != nil {
		return options, creditError("query credit types", err)
	}
	options.Types, err = pgx.CollectRows(rows, pgx.RowToStructByPos[service.CreditType])
	if err != nil {
		return options, creditError("read credit types", err)
	}
	err = r.db.QueryRow(ctx, `
		SELECT
			ARRAY(SELECT title FROM credit_competitions ORDER BY position),
			ARRAY(SELECT text FROM credit_rules ORDER BY position),
			ARRAY(
				SELECT a.title FROM attendances v
				JOIN activity_sessions s ON s.id = v.session_id
				JOIN activities a ON a.id = s.activity_id
				WHERE v.user_id = $1 AND a.kind = 'hackathon'
				GROUP BY a.title ORDER BY max(v.checked_in_at) DESC, a.title
			)
	`, userID).Scan(&options.Competitions, &options.Rules, &options.FromVisits)
	return options, creditError("read credit options", err)
}

func (r *CreditRepository) CreditApplications(ctx context.Context, userID int64) ([]service.CreditApplication, error) {
	rows, err := r.db.Query(ctx, "SELECT "+creditColumns+" FROM credit_applications WHERE user_id = $1 ORDER BY updated_at DESC, id", userID)
	if err != nil {
		return nil, creditError("query credit applications", err)
	}
	apps, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (service.CreditApplication, error) { return scanCredit(row) })
	return apps, creditError("read credit applications", err)
}

func (r *CreditRepository) CreditApplication(ctx context.Context, userID int64, id string) (service.CreditApplication, error) {
	app, err := scanCredit(r.db.QueryRow(ctx, "SELECT "+creditColumns+" FROM credit_applications WHERE id = $1 AND user_id = $2", id, userID))
	if errors.Is(err, pgx.ErrNoRows) {
		return app, domain.ErrResourceNotFound
	}
	return app, creditError("read credit application", err)
}

func (r *CreditRepository) SaveCreditApplication(ctx context.Context, userID int64, id string, d service.CreditDraft) (service.CreditApplication, error) {
	var app service.CreditApplication
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return app, creditError("begin credit application", err)
	}
	defer tx.Rollback(ctx)

	var fromMisis bool
	err = tx.QueryRow(ctx, "SELECT from_misis FROM users WHERE telegram_id = $1 FOR SHARE", userID).Scan(&fromMisis)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && !fromMisis) {
		return app, service.ErrCreditsForbidden
	}
	if err != nil {
		return app, creditError("read student", err)
	}
	if d.Type != nil {
		var known bool
		if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM credit_types WHERE id = $1)", *d.Type).Scan(&known); err != nil {
			return app, creditError("check credit type", err)
		}
		if !known {
			return app, service.ErrCreditUnknownType
		}
	}

	if id == "" {
		app, err = scanCredit(tx.QueryRow(ctx, `
			INSERT INTO credit_applications (user_id, type, competition, result, contribution, proofs, semester, status, comment, submitted_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, CASE WHEN $8 = 'draft' THEN NULL ELSE statement_timestamp() END)
			RETURNING `+creditColumns,
			userID, d.Type, d.Competition, d.Result, d.Contribution, d.Proofs, d.Semester, d.Status, d.Comment))
	} else {
		var status string
		err = tx.QueryRow(ctx, "SELECT status FROM credit_applications WHERE id = $1 AND user_id = $2 FOR UPDATE", id, userID).Scan(&status)
		if errors.Is(err, pgx.ErrNoRows) {
			return app, domain.ErrResourceNotFound
		}
		if err != nil {
			return app, creditError("lock credit application", err)
		}
		if status != "draft" && status != "changes" {
			return app, service.ErrCreditLocked
		}
		app, err = scanCredit(tx.QueryRow(ctx, `
			UPDATE credit_applications SET type = $3, competition = $4, result = $5, contribution = $6, proofs = $7,
				status = $8, comment = $9, updated_at = statement_timestamp(),
				submitted_at = CASE WHEN $8 = 'draft' THEN submitted_at ELSE statement_timestamp() END
			WHERE id = $1 AND user_id = $2
			RETURNING `+creditColumns,
			id, userID, d.Type, d.Competition, d.Result, d.Contribution, d.Proofs, d.Status, d.Comment))
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23514" {
		return app, service.ErrCreditInvalid
	}
	if err != nil {
		return app, creditError("save credit application", err)
	}
	return app, creditError("commit credit application", tx.Commit(ctx))
}
