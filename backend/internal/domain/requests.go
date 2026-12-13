package domain

import (
	"errors"
	"slices"
	"strings"
	"unicode/utf8"
)

var (
	ErrMentorClosed        = errors.New("mentor unavailable")
	ErrUnknownMentor       = errors.New("unknown mentor")
	ErrInvalidMentorGoal   = errors.New("invalid mentor request goal")
	ErrShortMentorDetails  = errors.New("mentor request details too short")
	ErrLongMentorDetails   = errors.New("mentor request details too long")
	ErrInvalidFeedbackType = errors.New("invalid feedback type")
	ErrShortFeedback       = errors.New("feedback text too short")
	ErrLongFeedback        = errors.New("feedback text too long")
	ErrLongFeedbackSubject = errors.New("feedback subject too long")
)

// MentorRequestReview is the only status a student can create: the coordinator reviews it.
const MentorRequestReview = "review"

const (
	MinMentorDetails   = 10
	MaxMentorDetails   = 2000
	MinFeedbackText    = 5
	MaxFeedbackText    = 2000
	MaxFeedbackSubject = 300
	FeedbackIdea       = "idea"
	FeedbackBug        = "bug"
	FeedbackAppeal     = "appeal"
)

var FeedbackTypes = []string{FeedbackIdea, FeedbackBug, FeedbackAppeal}

// MentorRequestDraft is a validated mentor request before it is stored.
type MentorRequestDraft struct {
	MentorID   *string
	MentorName *string
	Goal       string
	Details    string
}

// NewMentorRequest checks the goal against the program goals and trims the details.
func NewMentorRequest(goal, details string, goals []string) (MentorRequestDraft, error) {
	goal = strings.TrimSpace(goal)
	if !slices.Contains(goals, goal) {
		return MentorRequestDraft{}, ErrInvalidMentorGoal
	}
	details = strings.TrimSpace(details)
	if !utf8.ValidString(details) || utf8.RuneCountInString(details) < MinMentorDetails {
		return MentorRequestDraft{}, ErrShortMentorDetails
	}
	if utf8.RuneCountInString(details) > MaxMentorDetails {
		return MentorRequestDraft{}, ErrLongMentorDetails
	}
	return MentorRequestDraft{Goal: goal, Details: details}, nil
}

// FeedbackDraft is a validated feedback message before it is stored.
type FeedbackDraft struct {
	Type    string
	Subject *string
	Text    string
}

// NewFeedback validates the type and trims the text; an empty subject becomes nil.
func NewFeedback(kind string, subject *string, text string) (FeedbackDraft, error) {
	if !slices.Contains(FeedbackTypes, kind) {
		return FeedbackDraft{}, ErrInvalidFeedbackType
	}
	text = strings.TrimSpace(text)
	if !utf8.ValidString(text) || utf8.RuneCountInString(text) < MinFeedbackText {
		return FeedbackDraft{}, ErrShortFeedback
	}
	if utf8.RuneCountInString(text) > MaxFeedbackText {
		return FeedbackDraft{}, ErrLongFeedback
	}
	var normalized *string
	if subject != nil {
		if value := strings.TrimSpace(*subject); value != "" {
			if !utf8.ValidString(value) || utf8.RuneCountInString(value) > MaxFeedbackSubject {
				return FeedbackDraft{}, ErrLongFeedbackSubject
			}
			normalized = &value
		}
	}
	return FeedbackDraft{Type: kind, Subject: normalized, Text: text}, nil
}
