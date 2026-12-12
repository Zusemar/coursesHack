package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/service"
	"github.com/jackc/pgx/v5"
)

// Called under the same per-source advisory lock as the activity write.
// The lifecycle is intentionally independent of the content hash.
func syncInternship(ctx context.Context, tx pgx.Tx, e service.ExternalEvent, now time.Time) (service.ImportOutcome, error) {
	var seen, until *time.Time
	var technical, visible bool
	err := tx.QueryRow(ctx, `
		SELECT seen_at,visible_until,technical,internship_visible(l,$3)
		FROM internship_lifecycle l WHERE source=$1 AND external_id=$2 FOR UPDATE
	`, e.Source, e.ExternalID, now).Scan(&seen, &until, &technical, &visible)
	exists := err == nil
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return "", err
	}
	if e.Kind != "internship" {
		if exists {
			return service.ImportRejected, nil
		}
		return "", nil
	}
	var stamp *time.Time
	if !e.SeenAt.IsZero() {
		stamp = &e.SeenAt
	}
	if seen != nil && (stamp == nil || stamp.Before(*seen)) {
		return service.ImportRejected, nil
	}
	if e.Withdraw != "" {
		_, err = tx.Exec(ctx, `
		INSERT INTO internship_lifecycle(source,external_id,seen_at,reason,technical)
		VALUES ($1,$2,$3,$4,false)
		ON CONFLICT(source,external_id) DO UPDATE SET reason=excluded.reason,seen_at=excluded.seen_at
	`, e.Source, e.ExternalID, stamp, e.Withdraw)
		if err != nil {
			return "", err
		}
		_, err = tx.Exec(ctx, `
		UPDATE activities a SET published_at=NULL FROM external_imports x
		WHERE x.source=$1 AND x.external_id=$2 AND a.id=x.activity_id AND a.external AND a.kind='internship' AND a.published_at IS NOT NULL
	`, e.Source, e.ExternalID)
		return service.ImportWithdrawn, err
	}
	if exists && !visible && (!e.Reopen || stamp == nil || (seen != nil && !stamp.After(*seen))) {
		return service.ImportRejected, nil
	}
	ttl := e.StartsAt == nil && e.Deadline == nil && e.DeadlineOn == "" && e.StartsOn == ""
	if exists && ttl {
		if !technical {
			return service.ImportRejected, nil
		}
		if until != nil && until.Before(*e.VisibleUntil) {
			e.VisibleUntil = until
		}
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO internship_lifecycle(source,external_id,seen_at,visible_until,deadline_on,starts_on,technical)
		VALUES($1,$2,$3,$4,NULLIF($5,'')::date,NULLIF($6,'')::date,$7)
		ON CONFLICT(source,external_id) DO UPDATE SET
		seen_at=excluded.seen_at, visible_until=excluded.visible_until,
		deadline_on=excluded.deadline_on, starts_on=excluded.starts_on,
		technical=excluded.technical, reason=NULL
	`, e.Source, e.ExternalID, stamp, e.VisibleUntil, e.DeadlineOn, e.StartsOn, ttl)
	return "", err
}

// ExpireInternships is independent of network fetches. Take lifecycle row
// locks before touching activities, in the same order as syncInternship.
func (r *ExternalImportRepository) ExpireInternships(ctx context.Context, now time.Time) (int64, error) {
	tag, err := r.pool.Exec(ctx, `
		WITH expired AS (
		UPDATE internship_lifecycle l SET reason='expired'
		WHERE reason IS NULL AND NOT internship_visible(l,$1)
		RETURNING source,external_id
		)
		UPDATE activities a SET published_at=NULL
		FROM expired e JOIN external_imports x USING(source,external_id)
		WHERE a.id=x.activity_id AND a.external AND a.kind='internship' AND a.published_at IS NOT NULL
	`, now)
	return tag.RowsAffected(), catalogError("expire internships", err)
}
