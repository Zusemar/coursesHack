package service

import (
	"context"
	"errors"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
)

// ErrProfileUnavailable means that the profile store is temporarily unavailable.
var ErrProfileUnavailable = errors.New("profile store unavailable")

// Profile writes that return a profile read it within the same transaction.
type profileRepository interface {
	Me(context.Context, domain.Identity) (domain.Profile, error)
	Options(context.Context) ([]string, error)
	Institutes(context.Context) ([]domain.Institute, error)
	SetInterests(context.Context, domain.Identity, []string) ([]string, error)
	AdvanceOnboarding(context.Context, domain.Identity, []string) (domain.Profile, error)
	CompleteOnboarding(context.Context, domain.Identity, []string, *domain.EducationUpdate) (domain.Profile, error)
	SetEducation(context.Context, domain.Identity, domain.EducationUpdate) (domain.Profile, error)
}

type Profile struct {
	repository profileRepository
}

func NewProfile(repository profileRepository) *Profile {
	return &Profile{repository: repository}
}

type ProfileView struct {
	domain.Profile
	Role string
}

func (s *Profile) Me(ctx context.Context, identity domain.Identity) (ProfileView, error) {
	return profileView(s.repository.Me(ctx, identity))
}

func (s *Profile) Options(ctx context.Context) ([]string, error) {
	return s.repository.Options(ctx)
}

func (s *Profile) SetInterests(ctx context.Context, identity domain.Identity, labels []string) ([]string, error) {
	return s.repository.SetInterests(ctx, identity, labels)
}

func (s *Profile) Institutes(ctx context.Context) ([]domain.Institute, error) {
	return s.repository.Institutes(ctx)
}

func (s *Profile) AdvanceOnboarding(ctx context.Context, identity domain.Identity, labels []string) (ProfileView, error) {
	return profileView(s.repository.AdvanceOnboarding(ctx, identity, labels))
}

func (s *Profile) CompleteOnboarding(ctx context.Context, identity domain.Identity, labels []string, education domain.EducationUpdate) (ProfileView, error) {
	normalized, err := education.Normalize()
	if err != nil {
		return ProfileView{}, err
	}
	return profileView(s.repository.CompleteOnboarding(ctx, identity, labels, &normalized))
}

func (s *Profile) SkipOnboarding(ctx context.Context, identity domain.Identity) (ProfileView, error) {
	return profileView(s.repository.CompleteOnboarding(ctx, identity, nil, nil))
}

func (s *Profile) SetEducation(ctx context.Context, identity domain.Identity, education domain.EducationUpdate) (ProfileView, error) {
	normalized, err := education.Normalize()
	if err != nil {
		return ProfileView{}, err
	}
	return profileView(s.repository.SetEducation(ctx, identity, normalized))
}

func profileView(profile domain.Profile, err error) (ProfileView, error) {
	if err != nil {
		return ProfileView{}, err
	}
	role := "Участник ITAM"
	if !profile.Education.FromMisis {
		university := profile.Education.University
		if university == "" {
			university = "Студент другого вуза"
		}
		role = university + " · участник ITAM"
	}
	return ProfileView{Profile: profile, Role: role}, nil
}
