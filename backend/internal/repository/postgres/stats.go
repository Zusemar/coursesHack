package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/service"
	"github.com/jackc/pgx/v5"
)

// LoadStats reads current personal actions, interests and the profile date in one snapshot.
func (r *CatalogRepository) LoadStats(ctx context.Context, userID int64) (service.StatsData, error) {
	tx, err := beginCatalogSnapshot(ctx, r.db)
	if err != nil {
		return service.StatsData{}, err
	}
	defer tx.Rollback(ctx)

	var data service.StatsData
	var since time.Time
	err = tx.QueryRow(ctx, "SELECT created_at FROM users WHERE telegram_id = $1", userID).Scan(&since)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return service.StatsData{Actions: []service.StatsAction{}, Interests: []string{}}, nil
	case err != nil:
		return service.StatsData{}, catalogError("read stats profile", err)
	}
	data.UserSince = &since

	rows, err := tx.Query(ctx, `
		SELECT 'registration', r.created_at, a.id, a.kind, a.topic, a.is_demo
		FROM registrations r JOIN activities a ON a.id = r.activity_id
		WHERE r.user_id = $1
		UNION ALL
		SELECT 'enrollment', e.created_at, c.id, 'course', c.topic, c.is_demo
		FROM course_enrollments e JOIN courses c ON c.id = e.course_id
		WHERE e.user_id = $1
		UNION ALL
		SELECT 'visit', v.checked_in_at, a.id, a.kind, a.topic, a.is_demo
        FROM attendances v JOIN activity_sessions ss ON ss.id=v.session_id JOIN activities a ON a.id=ss.activity_id
        WHERE v.user_id=$1
        UNION ALL
        SELECT 'save', s.saved_at, a.id, a.kind, a.topic, a.is_demo
		FROM saved_activities s JOIN activities a ON a.id = s.activity_id
		WHERE s.user_id = $1
		ORDER BY 2, 1, 3
	`, userID)
	if err != nil {
		return service.StatsData{}, catalogError("query stats actions", err)
	}
	data.Actions, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (service.StatsAction, error) {
		var action service.StatsAction
		err := row.Scan(&action.Type, &action.At, &action.ItemID, &action.Kind, &action.Topic, &action.IsDemo)
		return action, err
	})
	if err != nil {
		return service.StatsData{}, catalogError("read stats actions", err)
	}
	if data.Interests, err = readInterests(ctx, tx, userID); err != nil {
		return service.StatsData{}, catalogError("read stats interests", err)
	}
	return data, nil
}
