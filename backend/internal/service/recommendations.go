package service

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"time"
)

type Recommendation struct {
	Activity Activity
	Score    float64
	Reasons  []RecommendationReason
}

type RecommendationReason struct {
	Type   string
	Weight float64
	Text   string
}

func (s *StudentFeed) Recommendations(ctx context.Context, viewerID int64, limit int) ([]Recommendation, error) {
	now := time.Now()
	data, err := s.repository.LoadRecommendationData(ctx, now, viewerID)
	if err != nil {
		return nil, err
	}
	return recommend(prepareFeedActivities(data.Activities, now), data.Interests, data.Hidden, now, limit), nil
}

func recommend(records []ActivityDetail, interests, hidden []string, now time.Time, limit int) []Recommendation {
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
		tags := ActivityTags(a.Activity)
		for _, interest := range interests {
			tag := strings.TrimSpace(NormalizeSearch(interest))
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
		return CompareActivities(a.Activity, b.Activity)
	})
	return result[:min(limit, len(result))]
}
