package domain

import (
	"errors"
	"strings"
	"testing"
)

func TestNewMentorRequest(t *testing.T) {
	goals := []string{"Выбрать направление"}
	draft, err := NewMentorRequest(" Выбрать направление ", "  Не знаю, куда идти дальше  ", goals)
	if err != nil || draft.Goal != "Выбрать направление" || draft.Details != "Не знаю, куда идти дальше" || draft.MentorID != nil {
		t.Fatal(draft, err)
	}
	for _, tc := range []struct {
		goal, details string
		want          error
	}{
		{"", "Не знаю, куда идти дальше", ErrInvalidMentorGoal},
		{"Другое", "Не знаю, куда идти дальше", ErrInvalidMentorGoal},
		{"Выбрать направление", "  коротко  ", ErrShortMentorDetails},
		{"Выбрать направление", strings.Repeat("я", MaxMentorDetails+1), ErrLongMentorDetails},
	} {
		if _, err := NewMentorRequest(tc.goal, tc.details, goals); !errors.Is(err, tc.want) {
			t.Errorf("%q/%d: %v", tc.goal, len(tc.details), err)
		}
	}
}

func TestNewFeedback(t *testing.T) {
	blank, subject := "   ", " Урок 3 "
	if draft, err := NewFeedback(FeedbackIdea, &blank, " Тёмная тема "); err != nil || draft.Subject != nil || draft.Text != "Тёмная тема" {
		t.Fatal(draft, err)
	}
	if draft, err := NewFeedback(FeedbackAppeal, &subject, "Был на занятии"); err != nil || *draft.Subject != "Урок 3" {
		t.Fatal(draft, err)
	}
	long := strings.Repeat("т", MaxFeedbackSubject+1)
	for _, tc := range []struct {
		kind, text string
		subject    *string
		want       error
	}{
		{"praise", "Всё отлично", nil, ErrInvalidFeedbackType},
		{FeedbackBug, " ой ", nil, ErrShortFeedback},
		{FeedbackBug, strings.Repeat("ы", MaxFeedbackText+1), nil, ErrLongFeedback},
		{FeedbackBug, "Не грузится", &long, ErrLongFeedbackSubject},
	} {
		if _, err := NewFeedback(tc.kind, tc.subject, tc.text); !errors.Is(err, tc.want) {
			t.Errorf("%s: %v", tc.kind, err)
		}
	}
}
