package service

import (
	"context"
	"errors"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
)

var ErrParticipationUnavailable = errors.New("participation store unavailable")

// Each command completes its reads, checks and writes in one transaction.
type participationRepository interface {
	Register(context.Context, domain.ProfileIdentity, string) (domain.DirectRegistration, bool, error)
	CancelRegistration(context.Context, int64, string) error
	SaveActivity(context.Context, domain.ProfileIdentity, string) (domain.SavedActivity, bool, error)
	RemoveSavedActivity(context.Context, int64, string) error
	SetEnrollment(context.Context, domain.ProfileIdentity, string, bool) error
}

type Participation struct {
	repository participationRepository
}

func NewParticipation(repository participationRepository) *Participation {
	return &Participation{repository: repository}
}

type RegistrationConfirmation struct {
	domain.DirectRegistration
	Status string
}

type CourseEnrollment struct {
	CourseID string
	Enrolled bool
}

func (s *Participation) Register(ctx context.Context, user domain.ProfileIdentity, activityID string) (RegistrationConfirmation, bool, error) {
	registration, created, err := s.repository.Register(ctx, user, activityID)
	registration.CreatedAt = registration.CreatedAt.UTC()
	return RegistrationConfirmation{DirectRegistration: registration, Status: domain.RegistrationConfirmed}, created, err
}

func (s *Participation) CancelRegistration(ctx context.Context, userID int64, activityID string) error {
	return s.repository.CancelRegistration(ctx, userID, activityID)
}

func (s *Participation) SaveActivity(ctx context.Context, user domain.ProfileIdentity, activityID string) (domain.SavedActivity, bool, error) {
	saved, created, err := s.repository.SaveActivity(ctx, user, activityID)
	saved.SavedAt = saved.SavedAt.UTC()
	return saved, created, err
}

func (s *Participation) RemoveSavedActivity(ctx context.Context, userID int64, activityID string) error {
	return s.repository.RemoveSavedActivity(ctx, userID, activityID)
}

func (s *Participation) SetEnrollment(ctx context.Context, user domain.ProfileIdentity, courseID string, enrolled bool) (CourseEnrollment, error) {
	err := s.repository.SetEnrollment(ctx, user, courseID, enrolled)
	return CourseEnrollment{CourseID: courseID, Enrolled: enrolled}, err
}
