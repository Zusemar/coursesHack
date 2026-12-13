package domain

import (
	"errors"
	"time"
)

var (
	ErrInvalidAnswer = errors.New("invalid homework answer")
	ErrNotEnrolled   = errors.New("not enrolled in course")
	ErrAlreadyGraded = errors.New("homework already graded")
)

type Homework struct {
	ID, Title, Description string
	Course                 CourseRef
	IsDemo, Enrolled       bool
	Deadline               *time.Time
	Submission             *Submission
}

type Submission struct {
	Answer          string
	SubmittedAt     time.Time
	Grade, Feedback *string
}

func (h Homework) Status(now time.Time) string {
	if h.Submission != nil {
		if h.Submission.Grade != nil {
			return "graded"
		}
		return "submitted"
	}
	if h.Deadline != nil && h.Deadline.Before(now) {
		return "overdue"
	}
	return "open"
}
