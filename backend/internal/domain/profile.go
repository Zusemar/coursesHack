package domain

import (
	"errors"
	"time"
)

var ErrUnknownInterest = errors.New("unknown interest")

type OnboardingStep string

const (
	OnboardingWelcome   OnboardingStep = "welcome"
	OnboardingInterests OnboardingStep = "interests"
	OnboardingDone      OnboardingStep = "done"
)

// ProfileIdentity comes from verified authentication and may refresh the profile name.
type ProfileIdentity struct {
	ID        int64
	FirstName string
	LastName  string
	AuthDate  time.Time
}

type Education struct {
	FromMisis  bool
	University string
}

type Profile struct {
	ID             int64
	FirstName      string
	LastName       string
	Interests      []string
	OnboardingStep OnboardingStep
	Education      Education
}

func (p Profile) Onboarded() bool {
	return p.OnboardingStep == OnboardingDone
}
