package postgres

import (
	"context"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
	"github.com/Zusemar/coursesHack/backend/internal/service"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// RequestRepository stores mentor requests and feedback.
type RequestRepository struct {
	pool *pgxpool.Pool
}

func NewRequestRepository(pool *pgxpool.Pool) *RequestRepository {
	return &RequestRepository{pool: pool}
}

func requestError(operation string, err error) error {
	return operationError(operation, err, service.ErrRequestsUnavailable)
}

// insertForUser stores the verified identity and runs insert in the same transaction.
func (r *RequestRepository) insertForUser(ctx context.Context, user domain.Identity, insert func(pgx.Tx) error) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return requestError("begin request transaction", err)
	}
	defer tx.Rollback(ctx)
	if err := upsertUser(ctx, tx, user); err != nil {
		return requestError("store user", err)
	}
	if err := insert(tx); err != nil {
		return err
	}
	return requestError("commit request", tx.Commit(ctx))
}

func (r *RequestRepository) CreateMentorRequest(ctx context.Context, user domain.Identity, draft domain.MentorRequestDraft) (service.MentorRequest, error) {
	result := service.MentorRequest{MentorID: draft.MentorID, MentorName: draft.MentorName, Goal: draft.Goal, Details: draft.Details}
	err := r.insertForUser(ctx, user, func(tx pgx.Tx) error {
		return requestError("insert mentor request", tx.QueryRow(ctx, `
			INSERT INTO mentor_requests (user_id, mentor_id, mentor_name, goal, details)
			VALUES ($1, $2, $3, $4, $5)
			RETURNING id::text, status, created_at
		`, user.ID, draft.MentorID, draft.MentorName, draft.Goal, draft.Details).Scan(&result.ID, &result.Status, &result.CreatedAt))
	})
	return result, err
}

func (r *RequestRepository) MentorRequests(ctx context.Context, userID int64) ([]service.MentorRequest, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id::text, mentor_id, mentor_name, goal, details, status, created_at
		FROM mentor_requests WHERE user_id = $1
		ORDER BY created_at DESC, id DESC
	`, userID)
	if err != nil {
		return nil, requestError("query mentor requests", err)
	}
	requests, err := pgx.CollectRows(rows, pgx.RowToStructByPos[service.MentorRequest])
	if err != nil {
		return nil, requestError("read mentor requests", err)
	}
	return requests, nil
}

func (r *RequestRepository) CreateFeedback(ctx context.Context, user domain.Identity, draft domain.FeedbackDraft) (service.Feedback, error) {
	result := service.Feedback{Type: draft.Type, Subject: draft.Subject, Text: draft.Text}
	err := r.insertForUser(ctx, user, func(tx pgx.Tx) error {
		return requestError("insert feedback", tx.QueryRow(ctx, `
			INSERT INTO feedback (user_id, type, subject, text)
			VALUES ($1, $2, $3, $4)
			RETURNING id::text, created_at
		`, user.ID, draft.Type, draft.Subject, draft.Text).Scan(&result.ID, &result.CreatedAt))
	})
	return result, err
}
