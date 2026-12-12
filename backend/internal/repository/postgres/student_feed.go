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

	records, err := readActivities(ctx, tx, now, userID, activityFilter{})
	if err != nil {
		return service.RecommendationData{}, err
	}
	interests, err := readInterests(ctx, tx, userID)
	if err != nil {
		return service.RecommendationData{}, catalogError("read recommendation interests", err)
	}
	var hidden []string
	err = tx.QueryRow(ctx, `
		SELECT ARRAY(SELECT activity_id FROM hidden_recommendations WHERE user_id = $1)
	`, userID).Scan(&hidden)
	if err != nil {
		return service.RecommendationData{}, catalogError("read hidden recommendations", err)
	}
	return service.RecommendationData{Activities: records, Interests: interests, Hidden: hidden}, nil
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
