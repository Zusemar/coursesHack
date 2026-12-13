package service

import (
	"context"
	"time"
)

type CheckinOption struct {
	ID, ActivityID, Title string
	StartsAt, EndsAt      time.Time
}

func (s *StudentFeed) CheckinOptions(ctx context.Context, viewerID int64) ([]CheckinOption, error) {
	now := time.Now()
	records, err := s.repository.LoadScheduledActivities(ctx, now, viewerID)
	if err != nil {
		return nil, err
	}

	cutoff := now.Add(-14 * 24 * time.Hour)
	options := []CheckinOption{}
	for _, record := range records {
		activity := record.Activity
		if activity.External || activity.Viewer.Registration == nil {
			continue
		}
		for _, session := range record.Sessions {
			if session.CheckedInAt == nil && !session.EndsAt.Before(cutoff) {
				options = append(options, CheckinOption{
					ID: session.ID, ActivityID: activity.ID, Title: activity.Title,
					StartsAt: session.StartsAt, EndsAt: session.EndsAt,
				})
			}
		}
	}
	return options, nil
}
