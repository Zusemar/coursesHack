package catalog

import (
	"context"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/auth"
	"github.com/Zusemar/coursesHack/backend/internal/repository/postgres"
	"github.com/Zusemar/coursesHack/backend/internal/service"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Store serves the calendar, home and recommendations during their migration.
type Store struct {
	db *pgxpool.Pool
}

func NewStore(db *pgxpool.Pool) *Store {
	return &Store{db: db}
}

type activityQuerier interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}

func readActivities(ctx context.Context, db activityQuerier, now time.Time) ([]service.ActivityDetail, error) {
	records, err := postgres.ReadCatalogActivities(ctx, db, now, auth.FromContext(ctx).ID)
	if err != nil {
		return nil, err
	}
	activities := make([]service.ActivityDetail, len(records))
	for i, record := range records {
		activities[i] = record.Prepare(now)
	}
	return activities, nil
}
