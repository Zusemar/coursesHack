package postgres

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
	"github.com/Zusemar/coursesHack/backend/internal/service"
	"github.com/jackc/pgx/v5"
)

// Issuance locks the session exclusively. Students may validate in parallel,
// but cannot observe a partial replacement. Read codes only after taking the lock.
func lockSession(ctx context.Context, tx pgx.Tx, id string, issue bool) (string, *string, error) {
	query := `
		SELECT a.id,a.course_id,a.external FROM activity_sessions s
		JOIN activities a ON a.id=s.activity_id
		WHERE s.id=$1 AND a.published_at<=now() FOR SHARE OF a
	`
	if issue {
		query += " FOR UPDATE OF s"
	} else {
		query += " FOR SHARE OF s"
	}
	var activity string
	var course *string
	var external bool
	err := tx.QueryRow(ctx, query, id).Scan(&activity, &course, &external)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil, domain.ErrResourceNotFound
	}
	if err != nil {
		return "", nil, err
	}
	if external {
		return "", nil, domain.ErrExternal
	}
	return activity, course, nil
}

func (r *ParticipationRepository) ReplaceCode(ctx context.Context, session string, hash []byte, ttl time.Duration) (time.Time, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return time.Time{}, err
	}
	defer tx.Rollback(ctx)
	if _, _, err = lockSession(ctx, tx, session, true); err != nil {
		return time.Time{}, err
	}
	if _, err = tx.Exec(ctx, `
		UPDATE checkin_codes SET revoked_at=statement_timestamp()
		WHERE session_id=$1 AND revoked_at IS NULL
	`, session); err != nil {
		return time.Time{}, err
	}
	var expires time.Time
	err = tx.QueryRow(ctx, `
		INSERT INTO checkin_codes(session_id,code_hash,expires_at)
		VALUES($1,$2,statement_timestamp()+$3::interval)
		ON CONFLICT(session_id,code_hash) DO NOTHING RETURNING expires_at
	`, session, hash, ttl).Scan(&expires)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, service.ErrCodeUsed
	}
	if err != nil {
		return time.Time{}, err
	}
	return expires, tx.Commit(ctx)
}

func (r *ParticipationRepository) ConfirmAttendance(ctx context.Context, uid int64, session string, hash []byte) (service.Attendance, error) {
	var result service.Attendance
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return result, err
	}
	defer tx.Rollback(ctx)
	activity, course, err := lockSession(ctx, tx, session, false)
	if err != nil {
		return result, err
	}
	var allowed bool
	if course == nil {
		err = tx.QueryRow(ctx, "SELECT true FROM registrations WHERE user_id=$1 AND activity_id=$2 FOR SHARE", uid, activity).Scan(&allowed)
	} else {
		err = tx.QueryRow(ctx, `
		SELECT true FROM courses c
		JOIN course_enrollments e ON c.id=e.course_id
		JOIN activities a ON a.course_id=c.id AND a.is_demo=c.is_demo
		WHERE e.user_id=$1 AND a.id=$2 AND c.published_at<=now() FOR SHARE OF c,e
	`, uid, activity).Scan(&allowed)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return result, service.ErrNotRegistered
	}
	if err != nil {
		return result, err
	}
	var codeID string
	err = tx.QueryRow(ctx, `
		SELECT id FROM checkin_codes WHERE session_id=$1 AND code_hash=$2
		AND revoked_at IS NULL AND valid_from<=statement_timestamp() AND expires_at>statement_timestamp() FOR SHARE
	`, session, hash).Scan(&codeID)
	if errors.Is(err, pgx.ErrNoRows) {
		return result, service.ErrWrongCode
	}
	if err != nil {
		return result, err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO attendances(user_id,session_id,checkin_code_id) VALUES($1,$2,$3)
		ON CONFLICT(user_id,session_id) DO NOTHING
	`, uid, session, codeID)
	if err != nil {
		return result, err
	}
	result.ActivityID, result.SessionID = activity, session
	err = tx.QueryRow(ctx, "SELECT id,checked_in_at FROM attendances WHERE user_id=$1 AND session_id=$2", uid, session).Scan(&result.ID, &result.CheckedInAt)
	if err != nil {
		return result, err
	}
	return result, tx.Commit(ctx)
}

func (r *ParticipationRepository) Visits(ctx context.Context, uid int64) ([]service.Visit, error) {
	rows, err := r.db.Query(ctx, `
		SELECT v.id,a.id,s.id,v.checked_in_at,a.title,a.art,a.color,s.starts_at,a.is_demo
		FROM attendances v JOIN activity_sessions s ON s.id=v.session_id JOIN activities a ON a.id=s.activity_id
		WHERE v.user_id=$1 ORDER BY v.checked_in_at DESC,v.id
	`, uid)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (service.Visit, error) {
		var v service.Visit
		err := row.Scan(&v.ID, &v.ActivityID, &v.SessionID, &v.CheckedInAt, &v.Title, &v.Art, &v.Color, &v.StartsAt, &v.IsDemo)
		return v, err
	})
}

type CheckinSession struct {
	ID, Title string
	StartsAt  time.Time
}

// ListCheckinSessions lists the published internal sessions an operator can issue a code for.
func (r *ParticipationRepository) ListCheckinSessions(ctx context.Context, sessionID string) ([]CheckinSession, error) {
	rows, err := r.db.Query(ctx, `
		SELECT s.id, a.title, s.starts_at
		FROM activity_sessions s JOIN activities a ON a.id=s.activity_id
		WHERE NOT a.external AND a.published_at<=now() AND ($1='' OR s.id=$1)
		ORDER BY s.starts_at, s.id
	`, sessionID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (CheckinSession, error) {
		var session CheckinSession
		err := row.Scan(&session.ID, &session.Title, &session.StartsAt)
		session.Title = strings.Join(strings.Fields(session.Title), " ")
		return session, err
	})
}
