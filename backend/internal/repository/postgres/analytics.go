package postgres

import (
	"context"
	_ "embed"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// RecordSignal accepts only existing users and published, non-demo items.
// Daily uniqueness makes retries and repeated rendering harmless.
func (r *CatalogRepository) RecordSignal(ctx context.Context, uid int64, entity, id, action string) error {
	_, err := r.db.Exec(ctx, `
 INSERT INTO analytics_events(user_id,entity,item_id,action)
 SELECT telegram_id,$2,$3,$4 FROM users WHERE telegram_id=$1 AND (
 ($2='app' AND $4='open') OR ($2='activity' AND EXISTS (SELECT 1 FROM activities WHERE id=$3 AND published_at<=now()
 AND NOT is_demo AND ($4 IN ('view','impression') OR ($4 IN ('outbound','save') AND external AND external_url IS NOT NULL))))
 OR ($2='course' AND $4 IN ('view','impression') AND EXISTS (SELECT 1 FROM courses WHERE id=$3 AND published_at<=now() AND NOT is_demo)))
 AND ($4 <> 'save' OR NOT EXISTS (
   SELECT 1 FROM analytics_events WHERE user_id=$1 AND entity=$2 AND item_id=$3 AND action='save'
     AND occurred_at >= date_trunc('day',now(),'Europe/Moscow')))
 ON CONFLICT DO NOTHING`, uid, entity, id, action)
	return err
}

//go:embed analytics.sql
var analyticsSQL string

//go:embed analytics_demo.sql
var demoAnalyticsSQL string

// One statement keeps current seats and period totals on the same snapshot.
func (r *CatalogRepository) Report(ctx context.Context, from, until time.Time, demo bool) ([][]string, error) {
	query := analyticsSQL
	if demo {
		query = demoAnalyticsSQL + strings.TrimPrefix(analyticsSQL, "WITH ")
	}
	rows, err := r.db.Query(ctx, query, from, until)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) ([]string, error) {
		values, err := row.Values()
		if err != nil {
			return nil, err
		}
		fields := make([]string, len(values))
		for i, value := range values {
			if value != nil {
				fields[i] = fmt.Sprint(value)
			}
		}
		return fields, nil
	})
}
