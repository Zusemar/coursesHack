package service

import (
	"context"
	"errors"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
)

// ErrRequestsUnavailable means that mentor requests and feedback cannot be stored right now.
var ErrRequestsUnavailable = errors.New("request store unavailable")

type MentorRequest struct {
	ID         string
	MentorID   *string
	MentorName *string
	Goal       string
	Details    string
	Status     string
	CreatedAt  time.Time
}

type Feedback struct {
	ID        string
	Type      string
	Subject   *string
	Text      string
	CreatedAt time.Time
}

type requestStore interface {
	CreateMentorRequest(ctx context.Context, user domain.Identity, draft domain.MentorRequestDraft) (MentorRequest, error)
	MentorRequests(ctx context.Context, userID int64) ([]MentorRequest, error)
	CreateFeedback(ctx context.Context, user domain.Identity, draft domain.FeedbackDraft) (Feedback, error)
}

// MentorDirectory resolves mentors and request goals of the mentor program.
type MentorDirectory interface {
	MentorName(id string) (string, bool)
	Accepting(id string) bool
	Goals() []string
}

type Requests struct {
	store   requestStore
	mentors MentorDirectory
}

func NewRequests(store requestStore, mentors MentorDirectory) *Requests {
	return &Requests{store: store, mentors: mentors}
}

// SendMentorRequest stores a request to a specific mentor or, with a nil mentorID, a request to pick one.
func (s *Requests) SendMentorRequest(ctx context.Context, user domain.Identity, mentorID *string, goal, details string) (MentorRequest, error) {
	draft, err := domain.NewMentorRequest(goal, details, s.mentors.Goals())
	if err != nil {
		return MentorRequest{}, err
	}
	if mentorID != nil {
		name, ok := s.mentors.MentorName(*mentorID)
		if !ok {
			return MentorRequest{}, domain.ErrUnknownMentor
		}
		if !s.mentors.Accepting(*mentorID) {
			return MentorRequest{}, domain.ErrMentorClosed
		}
		id := *mentorID
		draft.MentorID, draft.MentorName = &id, &name
	}
	return s.store.CreateMentorRequest(ctx, user, draft)
}

// MentorRequests lists the user's requests, newest first.
func (s *Requests) MentorRequests(ctx context.Context, userID int64) ([]MentorRequest, error) {
	return s.store.MentorRequests(ctx, userID)
}

func (s *Requests) SendFeedback(ctx context.Context, user domain.Identity, kind string, subject *string, text string) (Feedback, error) {
	draft, err := domain.NewFeedback(kind, subject, text)
	if err != nil {
		return Feedback{}, err
	}
	return s.store.CreateFeedback(ctx, user, draft)
}
