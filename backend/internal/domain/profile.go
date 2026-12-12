package domain

import (
	"errors"
)

var ErrUnknownInterest = errors.New("unknown interest")

type OnboardingStep string

const (
	OnboardingWelcome   OnboardingStep = "welcome"
	OnboardingInterests OnboardingStep = "interests"
	OnboardingDone      OnboardingStep = "done"
)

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
