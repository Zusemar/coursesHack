package service

import (
	"context"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
)

// RecommendationData is everything the personal selection is built from.
type RecommendationData struct {
	Activities []ActivityRecord
	// Interests are the onboarding selections with their dictionary tags.
	Interests []Interest
	// History lists registrations, course enrollments and saves, newest first.
	History []HistoryItem
	// Hidden holds activities the user marked as not interesting, HiddenTopics their topics.
	Hidden       []string
	HiddenTopics []string
	// Popularity counts current registrations per activity ID.
	Popularity map[string]int
}

type Interest struct {
	Label string
	Tags  []InterestTag
}

type InterestTag struct {
	Tag    string
	Weight float64
}

// HistoryItem is a personal action. A registration is a plan, not proof of attendance.
type HistoryItem struct {
	Type  string // registration, enrollment or save
	ID    string // activity ID, or course ID for an enrollment
	At    time.Time
	Title string
	Topic *string
	Tags  []string
}

type studentFeedRepository interface {
	OpenHomework(context.Context, int64) ([]domain.Homework, error)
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
