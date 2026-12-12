package postgres

import (
	"context"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
	"github.com/Zusemar/coursesHack/backend/internal/service"
	"github.com/jackc/pgx/v5"
)

func (r *CatalogRepository) LoadScheduledActivities(ctx context.Context, now time.Time, viewerID int64) ([]service.ActivityRecord, error) {
	return readActivities(ctx, r.db, now, viewerID, activityFilter{})
}

func (r *CatalogRepository) LoadRecommendationData(ctx context.Context, now time.Time, userID int64) (service.RecommendationData, error) {
	tx, err := beginCatalogSnapshot(ctx, r.db)
	if err != nil {
		return service.RecommendationData{}, err
	}
	defer tx.Rollback(ctx)

	data := service.RecommendationData{Popularity: map[string]int{}}
	if data.Activities, err = readActivities(ctx, tx, now, userID, activityFilter{}); err != nil {
		return service.RecommendationData{}, err
	}
	if data.Interests, err = readInterestTags(ctx, tx, userID); err != nil {
		return service.RecommendationData{}, catalogError("read recommendation interests", err)
	}
	if data.History, err = readRecommendationHistory(ctx, tx, userID); err != nil {
		return service.RecommendationData{}, catalogError("read recommendation history", err)
	}
	err = tx.QueryRow(ctx, `
		SELECT ARRAY(SELECT activity_id FROM hidden_recommendations WHERE user_id = $1 ORDER BY activity_id),
		       ARRAY(SELECT a.topic FROM hidden_recommendations h JOIN activities a ON a.id = h.activity_id
		             WHERE h.user_id = $1 AND a.topic IS NOT NULL ORDER BY a.id)
	`, userID).Scan(&data.Hidden, &data.HiddenTopics)
	if err != nil {
		return service.RecommendationData{}, catalogError("read hidden recommendations", err)
	}
	rows, err := tx.Query(ctx, "SELECT activity_id, count(*) FROM registrations GROUP BY activity_id")
	if err != nil {
		return service.RecommendationData{}, catalogError("query activity popularity", err)
	}
	var id string
	var count int
	_, err = pgx.ForEachRow(rows, []any{&id, &count}, func() error {
		data.Popularity[id] = count
		return nil
	})
	if err != nil {
		return service.RecommendationData{}, catalogError("read activity popularity", err)
	}
	return data, nil
}

// readInterestTags returns the selected interests with their dictionary tags.
func readInterestTags(ctx context.Context, tx pgx.Tx, userID int64) ([]service.Interest, error) {
	rows, err := tx.Query(ctx, `
		SELECT o.label,
		       COALESCE(array_agg(t.tag ORDER BY t.tag) FILTER (WHERE t.tag IS NOT NULL), '{}'),
		       COALESCE(array_agg(t.weight ORDER BY t.tag) FILTER (WHERE t.tag IS NOT NULL), '{}')
		FROM user_interests i
		JOIN interest_options o ON o.id = i.interest_id
		LEFT JOIN interest_tags t ON t.interest_id = o.id
		WHERE i.user_id = $1
		GROUP BY o.id, o.label, o.sort_order
		ORDER BY o.sort_order, o.id
	`, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (service.Interest, error) {
		var interest service.Interest
		var tags []string
		var weights []float64
		if err := row.Scan(&interest.Label, &tags, &weights); err != nil {
			return interest, err
		}
		interest.Tags = make([]service.InterestTag, len(tags))
		for i := range tags {
			interest.Tags[i] = service.InterestTag{Tag: tags[i], Weight: weights[i]}
		}
		return interest, nil
	})
}

// readRecommendationHistory returns personal actions that describe what the user likes.
// A registration is a plan, not proof of attendance.
func readRecommendationHistory(ctx context.Context, tx pgx.Tx, userID int64) ([]service.HistoryItem, error) {
	rows, err := tx.Query(ctx, `
		SELECT 'registration', r.created_at, a.id, a.title, a.topic, a.tags
		FROM registrations r JOIN activities a ON a.id = r.activity_id
		WHERE r.user_id = $1
		UNION ALL
		SELECT 'enrollment', e.created_at, c.id, c.title, c.topic, c.tags
		FROM course_enrollments e JOIN courses c ON c.id = e.course_id
		WHERE e.user_id = $1
		UNION ALL
		SELECT 'save', s.saved_at, a.id, a.title, a.topic, a.tags
		FROM saved_activities s JOIN activities a ON a.id = s.activity_id
		WHERE s.user_id = $1
		ORDER BY 2 DESC, 1, 3
	`, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (service.HistoryItem, error) {
		var item service.HistoryItem
		err := row.Scan(&item.Type, &item.At, &item.ID, &item.Title, &item.Topic, &item.Tags)
		return item, err
	})
}

func (r *CatalogRepository) SetRecommendationHidden(ctx context.Context, user domain.Identity, id string, hidden bool) error {
	err := withPublishedActivityLock(ctx, r.db, id, func(tx pgx.Tx, _ domain.DirectRegistrationRules) error {
		if !hidden {
			_, err := tx.Exec(ctx, "DELETE FROM hidden_recommendations WHERE user_id = $1 AND activity_id = $2", user.ID, id)
			return err
		}
		if err := upsertUser(ctx, tx, user); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO hidden_recommendations (user_id, activity_id) VALUES ($1, $2)
			ON CONFLICT (user_id, activity_id) DO NOTHING
		`, user.ID, id)
		return err
	})
	if err != nil {
		return catalogError("change activity links", err)
	}
	return nil
}
