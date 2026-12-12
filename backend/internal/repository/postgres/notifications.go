package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
	"github.com/Zusemar/coursesHack/backend/internal/service"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type NotificationRepository struct {
	pool *pgxpool.Pool
}

func NewNotificationRepository(pool *pgxpool.Pool) *NotificationRepository {
	return &NotificationRepository{pool: pool}
}

func notificationError(operation string, err error) error {
	return operationError(operation, err, service.ErrNotificationsUnavailable)
}

// LoadNotificationUsers reads every subscribed user in a separate read-only snapshot.
func (r *NotificationRepository) LoadNotificationUsers(ctx context.Context, now time.Time) ([]service.NotificationUser, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT telegram_id, notifications_enabled_at FROM users
		WHERE notifications_enabled ORDER BY telegram_id
	`)
	if err != nil {
		return nil, notificationError("query subscribed users", err)
	}
	users, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (service.NotificationUser, error) {
		var user service.NotificationUser
		err := row.Scan(&user.ID, &user.EnabledAt)
		return user, err
	})
	if err != nil {
		return nil, notificationError("read subscribed users", err)
	}
	for i := range users {
		if err := r.loadUser(ctx, now, &users[i]); err != nil {
			return nil, err
		}
	}
	return users, nil
}

func (r *NotificationRepository) loadUser(ctx context.Context, now time.Time, user *service.NotificationUser) error {
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return notificationError("start notification snapshot", err)
	}
	defer tx.Rollback(ctx)

	if user.Activities, err = readActivities(ctx, tx, now, user.ID, activityFilter{}); err != nil {
		return err
	}
	if user.Interests, err = readInterests(ctx, tx, user.ID); err != nil {
		return notificationError("read interests", err)
	}
	if err := tx.QueryRow(ctx, `
		SELECT ARRAY(SELECT activity_id FROM hidden_recommendations WHERE user_id = $1)
	`, user.ID).Scan(&user.Hidden); err != nil {
		return notificationError("read hidden recommendations", err)
	}

	rows, err := tx.Query(ctx, `
		SELECT session_id, starts_at, building, room FROM notification_session_snapshots WHERE user_id = $1
	`, user.ID)
	if err != nil {
		return notificationError("query session snapshots", err)
	}
	snapshots, err := pgx.CollectRows(rows, pgx.RowToStructByPos[service.SessionSnapshot])
	if err != nil {
		return notificationError("read session snapshots", err)
	}
	user.Snapshots = make(map[string]service.SessionSnapshot, len(snapshots))
	for _, s := range snapshots {
		user.Snapshots[s.SessionID] = s
	}

	rows, err = tx.Query(ctx, `
		SELECT id, published_at FROM activities
		WHERE published_at > $1 AND published_at > $2::timestamptz - $3::interval AND published_at <= $2
	`, user.EnabledAt, now, fmt.Sprintf("%d seconds", int(service.NewActivityWindow.Seconds())))
	if err != nil {
		return notificationError("query new activities", err)
	}
	user.Published = map[string]time.Time{}
	var id string
	var published time.Time
	if _, err := pgx.ForEachRow(rows, []any{&id, &published}, func() error {
		user.Published[id] = published
		return nil
	}); err != nil {
		return notificationError("read new activities", err)
	}
	return nil
}

// EnqueueNotifications stores messages and snapshots atomically. A repeated key is ignored.
// Nothing is stored if the user turned notifications off in the meantime.
func (r *NotificationRepository) EnqueueNotifications(ctx context.Context, userID int64, notifications []service.Notification, snapshots []service.SessionSnapshot) error {
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var enabled bool
		err := tx.QueryRow(ctx, "SELECT notifications_enabled FROM users WHERE telegram_id = $1 FOR SHARE", userID).Scan(&enabled)
		if err != nil || !enabled {
			return err
		}
		batch := &pgx.Batch{}
		for _, n := range notifications {
			batch.Queue(`
				INSERT INTO notification_deliveries (user_id, kind, dedupe_key, activity_id, body, button_url, expires_at)
				VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''), $7)
				ON CONFLICT (user_id, dedupe_key) DO NOTHING
			`, userID, n.Kind, n.Key, n.ActivityID, n.Text, n.ButtonURL, n.ExpiresAt)
		}
		for _, s := range snapshots {
			batch.Queue(`
				INSERT INTO notification_session_snapshots (user_id, session_id, starts_at, building, room)
				VALUES ($1, $2, $3, $4, $5)
				ON CONFLICT (user_id, session_id) DO UPDATE
				SET starts_at = EXCLUDED.starts_at, building = EXCLUDED.building, room = EXCLUDED.room
			`, userID, s.SessionID, s.StartsAt, s.Building, s.Room)
		}
		return tx.SendBatch(ctx, batch).Close()
	})
	if err != nil {
		return notificationError("enqueue notifications", err)
	}
	return nil
}

// ClaimDeliveries leases due messages until retryAt and counts the attempt.
func (r *NotificationRepository) ClaimDeliveries(ctx context.Context, now time.Time, limit int, retryAt time.Time) ([]service.Delivery, error) {
	rows, err := r.pool.Query(ctx, `
		WITH due AS (
		    SELECT id FROM notification_deliveries
		    WHERE status = 'pending' AND next_attempt_at <= $1
		    ORDER BY next_attempt_at, id
		    LIMIT $2
		    FOR UPDATE SKIP LOCKED
		)
		UPDATE notification_deliveries d
		SET attempts = d.attempts + 1, next_attempt_at = $3
		FROM due, users u
		WHERE d.id = due.id AND u.telegram_id = d.user_id
		RETURNING d.id, d.user_id, d.body, COALESCE(d.button_url, ''), d.attempts, d.expires_at, u.notifications_enabled
	`, now, limit, retryAt)
	if err != nil {
		return nil, notificationError("claim deliveries", err)
	}
	deliveries, err := pgx.CollectRows(rows, pgx.RowToStructByPos[service.Delivery])
	if err != nil {
		return nil, notificationError("read claimed deliveries", err)
	}
	return deliveries, nil
}

// FinishDelivery saves the result. A pending status keeps the lease set by the claim as the next attempt.
func (r *NotificationRepository) FinishDelivery(ctx context.Context, id int64, status, lastError string, now time.Time) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE notification_deliveries
		SET status = $2::text, last_error = NULLIF($3::text, ''),
		    sent_at = CASE WHEN $2::text = 'sent' THEN $4::timestamptz END
		WHERE id = $1
	`, id, status, lastError, now)
	return notificationError("finish delivery", err)
}

func (r *NotificationRepository) DisableNotifications(ctx context.Context, userID int64) error {
	_, err := r.pool.Exec(ctx, "UPDATE users SET notifications_enabled = false WHERE telegram_id = $1", userID)
	return notificationError("disable notifications", err)
}

func (r *NotificationRepository) NotificationSettings(ctx context.Context, userID int64, recent int) (bool, []service.DeliveryRecord, error) {
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return false, nil, notificationError("start settings snapshot", err)
	}
	defer tx.Rollback(ctx)
	var enabled bool
	err = tx.QueryRow(ctx, `
		SELECT COALESCE((SELECT notifications_enabled FROM users WHERE telegram_id = $1), false)
	`, userID).Scan(&enabled)
	if err != nil {
		return false, nil, notificationError("read notification setting", err)
	}
	rows, err := tx.Query(ctx, `
		SELECT kind, body, status, created_at, sent_at FROM notification_deliveries
		WHERE user_id = $1 ORDER BY created_at DESC, id DESC LIMIT $2
	`, userID, recent)
	if err != nil {
		return false, nil, notificationError("query deliveries", err)
	}
	records, err := pgx.CollectRows(rows, pgx.RowToStructByPos[service.DeliveryRecord])
	if err != nil {
		return false, nil, notificationError("read deliveries", err)
	}
	return enabled, records, nil
}

// SetNotificationsEnabled keeps the first opt-in moment while the switch stays on, so turning it on
// again later does not announce cards published while it was off.
func (r *NotificationRepository) SetNotificationsEnabled(ctx context.Context, user domain.Identity, enabled bool, now time.Time) error {
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if err := upsertUser(ctx, tx, user); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			UPDATE users SET notifications_enabled = $2,
			    notifications_enabled_at = CASE
			        WHEN $2 AND NOT notifications_enabled THEN $3
			        ELSE notifications_enabled_at
			    END
			WHERE telegram_id = $1
		`, user.ID, enabled, now)
		return err
	})
	return notificationError("set notifications", err)
}
