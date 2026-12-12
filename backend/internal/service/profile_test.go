package service

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
)

type profileTestRepository struct {
	profileRepository
	identity  domain.Identity
	education *domain.EducationUpdate
	labels    []string
	writes    int
	err       error
}

func (r *profileTestRepository) CompleteOnboarding(_ context.Context, identity domain.Identity, labels []string, education *domain.EducationUpdate) (domain.Profile, error) {
	r.writes++
	r.identity, r.labels, r.education = identity, labels, education
	return domain.Profile{ID: identity.ID, OnboardingStep: domain.OnboardingDone}, r.err
}

func (r *profileTestRepository) SetEducation(ctx context.Context, identity domain.Identity, education domain.EducationUpdate) (domain.Profile, error) {
	return r.CompleteOnboarding(ctx, identity, nil, &education)
}

func TestProfileOnboardingAndEducation(t *testing.T) {
	ctx := context.Background()
	identity := domain.Identity{ID: 123}
	repo := &profileTestRepository{}
	profiles := NewProfile(repo)
	group, institute := "биВТ — 25_15", "ikn"
	selection := []string{"Go"}
	input := domain.EducationUpdate{FromMisis: true, InstituteID: &institute, Group: &group}

	profile, err := profiles.CompleteOnboarding(ctx, identity, selection, input)
	if err != nil || !profile.Onboarded() || repo.identity.ID != identity.ID || !slices.Equal(repo.labels, selection) ||
		repo.education == nil || *repo.education.Group != "БИВТ-25-15" || *repo.education.InstituteID != "ikn" {
		t.Fatalf("completion: profile=%+v repo=%+v error=%v", profile, repo, err)
	}

	invalid := "broken"
	if _, err := profiles.SetEducation(ctx, identity, domain.EducationUpdate{FromMisis: true, Group: &invalid}); !errors.Is(err, domain.ErrInvalidGroup) || repo.writes != 1 {
		t.Fatalf("invalid edit: writes=%d error=%v", repo.writes, err)
	}

	repo.err = domain.ErrUnknownInstitute
	if _, err := profiles.SetEducation(ctx, identity, input); !errors.Is(err, domain.ErrUnknownInstitute) {
		t.Fatalf("unknown institute: %v", err)
	}
	repo.err = nil

	if profile, err := profiles.SkipOnboarding(ctx, identity); err != nil || !profile.Onboarded() ||
		repo.labels != nil || repo.education != nil || repo.identity.ID != identity.ID {
		t.Fatalf("skip: profile=%+v repo=%+v error=%v", profile, repo, err)
	}
}
