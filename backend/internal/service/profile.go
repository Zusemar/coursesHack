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
	Me(context.Context, domain.ProfileIdentity) (domain.Profile, error)
	Options(context.Context) ([]string, error)
	SetInterests(context.Context, domain.ProfileIdentity, []string) ([]string, error)
	StartOnboardingInterests(context.Context, domain.ProfileIdentity) (domain.Profile, error)
	CompleteOnboarding(context.Context, domain.ProfileIdentity, []string, domain.Education) (domain.Profile, error)
	SetEducation(context.Context, domain.ProfileIdentity, domain.Education) (domain.Profile, error)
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

func (s *Profile) Me(ctx context.Context, identity domain.ProfileIdentity) (ProfileView, error) {
	return profileView(s.repository.Me(ctx, identity))
}

func (s *Profile) Options(ctx context.Context) ([]string, error) {
	return s.repository.Options(ctx)
}

func (s *Profile) SetInterests(ctx context.Context, identity domain.ProfileIdentity, labels []string) ([]string, error) {
	return s.repository.SetInterests(ctx, identity, labels)
}

func (s *Profile) StartOnboardingInterests(ctx context.Context, identity domain.ProfileIdentity) (ProfileView, error) {
	return profileView(s.repository.StartOnboardingInterests(ctx, identity))
}

func (s *Profile) CompleteOnboarding(ctx context.Context, identity domain.ProfileIdentity, labels []string, education domain.Education) (ProfileView, error) {
	return profileView(s.repository.CompleteOnboarding(ctx, identity, labels, normalizeEducation(education)))
}

func (s *Profile) SetEducation(ctx context.Context, identity domain.ProfileIdentity, education domain.Education) (ProfileView, error) {
	return profileView(s.repository.SetEducation(ctx, identity, normalizeEducation(education)))
}

func normalizeEducation(education domain.Education) domain.Education {
	if education.FromMisis {
		education.University = ""
	}
	return education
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
