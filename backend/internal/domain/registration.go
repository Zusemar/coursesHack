package domain

import (
	"errors"
	"time"
)

var (
	ErrResourceNotFound     = errors.New("catalog resource not found")
	ErrExternal             = errors.New("external activity")
	ErrRegistrationDisabled = errors.New("direct registration disabled")
	ErrRegistrationClosed   = errors.New("registration closed")
	ErrRegistrationFull     = errors.New("registration full")
	ErrEnrollmentClosed     = errors.New("enrollment closed")
)

const RegistrationConfirmed = "confirmed"

type DirectRegistration struct {
	ID         string
	ActivityID string
	CreatedAt  time.Time
}

type SavedActivity struct {
	ActivityID string
	SavedAt    time.Time
}

// DirectRegistrationRules describes the policy for a new direct registration.
type DirectRegistrationRules struct {
	External     bool
	Enabled      bool
	CourseLesson bool
	Deadline     *time.Time
	Capacity     *int
}

func (r DirectRegistrationRules) SeatsLeft(registered int) *int {
	if r.Capacity == nil || r.External || r.CourseLesson {
		return nil
	}
	left := max(0, *r.Capacity-registered)
	return &left
}

func (r DirectRegistrationRules) CheckAvailability(now time.Time, futureSession bool, seatsLeft *int) error {
	switch {
	case r.External:
		return ErrExternal
	case !r.Enabled || r.CourseLesson:
		return ErrRegistrationDisabled
	case !futureSession || (r.Deadline != nil && !r.Deadline.After(now)):
		return ErrRegistrationClosed
	case seatsLeft != nil && *seatsLeft == 0:
		return ErrRegistrationFull
	default:
		return nil
	}
}

func (r DirectRegistrationRules) State(now time.Time, futureSession bool, seatsLeft *int) string {
	switch r.CheckAvailability(now, futureSession, seatsLeft) {
	case ErrExternal:
		return "external"
	case ErrRegistrationDisabled:
		return "disabled"
	case ErrRegistrationClosed:
		return "closed"
	case ErrRegistrationFull:
		return "full"
	default:
		return "open"
	}
}
