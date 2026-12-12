package catalog

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/auth"
	"github.com/Zusemar/coursesHack/backend/internal/domain"
	"github.com/Zusemar/coursesHack/backend/internal/repository/postgres"
	"github.com/Zusemar/coursesHack/backend/internal/service"
	"github.com/jackc/pgx/v5"
)

type Recommendation struct {
	Activity service.Activity
	Score    float64
	Reasons  []RecommendationReason
}

type RecommendationReason struct {
	Type   string  `json:"type"`
	Weight float64 `json:"weight"`
	Text   string  `json:"text"`
}

func (s *Store) Recommendations(ctx context.Context, limit int) ([]Recommendation, error) {
	now := time.Now()
	records, interests, hidden, err := s.recommendationData(ctx, now, auth.FromContext(ctx).ID)
	if err != nil {
		return nil, err
	}
	return recommend(records, interests, hidden, now, limit), nil
}

func (s *Store) recommendationData(ctx context.Context, now time.Time, userID int64) ([]service.ActivityDetail, []string, []string, error) {
	tx, err := postgres.BeginCatalogSnapshot(ctx, s.db)
	if err != nil {
		return nil, nil, nil, err
	}
	defer tx.Rollback(ctx)

	records, err := readActivities(ctx, tx, now)
	if err != nil {
		return nil, nil, nil, err
	}
	interests, err := postgres.ReadInterests(ctx, tx, userID)
	if err != nil {
		return nil, nil, nil, postgres.CatalogError("read recommendation interests", err)
	}
	var hidden []string
	err = tx.QueryRow(ctx, `
		SELECT ARRAY(SELECT activity_id FROM hidden_recommendations WHERE user_id = $1)
	`, userID).Scan(&hidden)
	if err != nil {
		return nil, nil, nil, postgres.CatalogError("read hidden recommendations", err)
	}
	return records, interests, hidden, nil
}

func recommend(records []service.ActivityDetail, interests, hidden []string, now time.Time, limit int) []Recommendation {
	hiddenIDs := make(map[string]bool, len(hidden))
	for _, id := range hidden {
		hiddenIDs[id] = true
	}
	result := []Recommendation{}
	soon := now.Add(7 * 24 * time.Hour)
	for _, record := range records {
		a := record.Activity
		if !record.VisibleInList(now) || hiddenIDs[a.ID] || a.Viewer.Registration != nil ||
			(a.Deadline != nil && !a.Deadline.After(now)) || (a.Session == nil && a.Deadline == nil) {
			continue
		}

		rec := Recommendation{Activity: a}
		tags := service.ActivityTags(a.Activity)
		for _, interest := range interests {
			tag := strings.TrimSpace(service.NormalizeSearch(interest))
			if _, ok := tags[tag]; ok {
				rec.Reasons = append(rec.Reasons, RecommendationReason{"interest", 3, fmt.Sprintf("Вы выбрали интерес «%s»", interest)})
				delete(tags, tag)
			}
		}
		if len(interests) != 0 && len(rec.Reasons) == 0 {
			continue
		}
		if a.Deadline != nil && !a.Deadline.After(soon) {
			rec.Reasons = append(rec.Reasons, RecommendationReason{"deadline", 1.2, "Скоро закончится приём заявок"})
		}
		if a.Session != nil && !a.Session.StartsAt.Before(now) && !a.Session.StartsAt.After(soon) {
			rec.Reasons = append(rec.Reasons, RecommendationReason{"soon", 0.6, "Начнётся в ближайшие семь дней"})
		}
		if len(rec.Reasons) == 0 {
			if a.Session != nil {
				text := "Предстоящее занятие"
				if a.Session.StartsAt.Before(now) {
					text = "Занятие уже идёт"
				}
				rec.Reasons = append(rec.Reasons, RecommendationReason{"soon", 0.1, text})
			} else {
				rec.Reasons = append(rec.Reasons, RecommendationReason{"deadline", 0.1, "Открыт приём заявок"})
			}
		}
		// Sum in tenths so equal combinations stay equal for the date tie-break.
		var tenths int
		for _, reason := range rec.Reasons {
			tenths += int(reason.Weight * 10)
		}
		rec.Score = float64(tenths) / 10
		result = append(result, rec)
	}
	slices.SortFunc(result, func(a, b Recommendation) int {
		if order := cmp.Compare(b.Score, a.Score); order != 0 {
			return order
		}
		return service.CompareActivities(a.Activity, b.Activity)
	})
	return result[:min(limit, len(result))]
}

func (s *Store) SetRecommendationHidden(ctx context.Context, user auth.Identity, id string, hidden bool) error {
	err := postgres.WithPublishedActivityLock(ctx, s.db, id, func(tx pgx.Tx, _ domain.DirectRegistrationRules) error {
		if !hidden {
			_, err := tx.Exec(ctx, "DELETE FROM hidden_recommendations WHERE user_id = $1 AND activity_id = $2", user.ID, id)
			return err
		}
		if err := postgres.UpsertUser(ctx, tx, domain.ProfileIdentity(user)); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO hidden_recommendations (user_id, activity_id) VALUES ($1, $2)
			ON CONFLICT (user_id, activity_id) DO NOTHING
		`, user.ID, id)
		return err
	})
	if err != nil {
		return postgres.CatalogError("change activity links", err)
	}
	return nil
}
