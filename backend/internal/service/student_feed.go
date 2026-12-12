package service

import (
	"context"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
)

type RecommendationData struct {
	Activities []ActivityRecord
	Interests  []string
	Hidden     []string
}

type studentFeedRepository interface {
	LoadScheduledActivities(ctx context.Context, now time.Time, viewerID int64) ([]ActivityRecord, error)
	LoadRecommendationData(ctx context.Context, now time.Time, viewerID int64) (RecommendationData, error)
	SetRecommendationHidden(ctx context.Context, user domain.Identity, id string, hidden bool) error
}

type StudentFeed struct {
	repository studentFeedRepository
}

func NewStudentFeed(repository studentFeedRepository) *StudentFeed {
	return &StudentFeed{repository: repository}
}

func (s *StudentFeed) loadActivities(ctx context.Context, now time.Time, viewerID int64) ([]ActivityDetail, error) {
	records, err := s.repository.LoadScheduledActivities(ctx, now, viewerID)
	if err != nil {
		return nil, err
	}
	return prepareFeedActivities(records, now), nil
}

func prepareFeedActivities(records []ActivityRecord, now time.Time) []ActivityDetail {
	activities := make([]ActivityDetail, len(records))
	for i, record := range records {
		activities[i] = record.Prepare(now)
	}
	return activities
}

func (s *StudentFeed) SetRecommendationHidden(ctx context.Context, user domain.Identity, id string, hidden bool) error {
	return s.repository.SetRecommendationHidden(ctx, user, id, hidden)
}
