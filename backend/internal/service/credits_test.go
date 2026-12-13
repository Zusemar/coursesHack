package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

type fakeCreditStore struct {
	options CreditOptions
	saved   CreditDraft
	calls   int
}

func (f *fakeCreditStore) CreditOptions(context.Context, int64) (CreditOptions, error) {
	return f.options, nil
}

func (f *fakeCreditStore) CreditApplications(context.Context, int64) ([]CreditApplication, error) {
	return nil, nil
}

func (f *fakeCreditStore) CreditApplication(context.Context, int64, string) (CreditApplication, error) {
	return CreditApplication{}, nil
}

func (f *fakeCreditStore) SaveCreditApplication(_ context.Context, _ int64, _ string, d CreditDraft) (CreditApplication, error) {
	f.saved, f.calls = d, f.calls+1
	return CreditApplication{Status: d.Status, Comment: d.Comment, Semester: d.Semester, Proofs: d.Proofs}, nil
}

func TestSemester(t *testing.T) {
	for _, tc := range []struct {
		date string
		want string
	}{
		{"2026-09-01", "Осень 2026"}, {"2026-12-31", "Осень 2026"}, {"2027-01-20", "Осень 2026"},
		{"2027-02-01", "Весна 2027"}, {"2027-08-31", "Весна 2027"},
	} {
		at, _ := time.Parse(time.DateOnly, tc.date)
		if got := Semester(at); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.date, got, tc.want)
		}
	}
}

func TestCreditOptionsPutVisitsFirst(t *testing.T) {
	store := &fakeCreditStore{options: CreditOptions{FromVisits: []string{"Хакатон ML-сервисов", "Осенний хакатон"}, Competitions: []string{"ICPC", "Хакатон ML-сервисов"}}}
	options, err := NewCredits(store, time.UTC).Options(context.Background(), 1)
	if err != nil || strings.Join(options.Competitions, "|") != "Хакатон ML-сервисов|Осенний хакатон|ICPC" {
		t.Fatalf("%v %v", options.Competitions, err)
	}
}

func TestCreditSaveValidation(t *testing.T) {
	store := &fakeCreditStore{}
	credits := NewCredits(store, time.UTC)
	credits.now = func() time.Time { return time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC) }
	ctx := context.Background()

	blank := " "
	app, err := credits.Save(ctx, 1, "", CreditDraft{Type: &blank, Competition: "  ", Proofs: []string{" ", "a.pdf", "a.pdf"}})
	if err != nil || app.Status != "draft" || app.Comment != "" || app.Semester != "Осень 2026" || store.saved.Type != nil || len(app.Proofs) != 1 {
		t.Fatalf("draft: %+v %v", app, err)
	}

	_, err = credits.Save(ctx, 1, "", CreditDraft{Submit: true, Result: "1 место"})
	var incomplete *CreditIncompleteError
	if !errors.As(err, &incomplete) || err.Error() != "Заполните: тип достижения, соревнование, подтверждение" {
		t.Fatalf("incomplete: %v", err)
	}

	prize := "prize"
	app, err = credits.Save(ctx, 1, "", CreditDraft{Submit: true, Type: &prize, Competition: "ICPC", Result: "финал", Proofs: []string{"https://icpc.global"}})
	if err != nil || app.Status != "review" || app.Comment == "" {
		t.Fatalf("submit: %+v %v", app, err)
	}

	calls := store.calls
	many := make([]string, maxCreditProofs+1)
	for i := range many {
		many[i] = strings.Repeat("x", i+1)
	}
	for _, draft := range []CreditDraft{
		{Competition: strings.Repeat("я", maxCreditTitle+1)},
		{Contribution: "bad\x00byte"},
		{Proofs: many},
		{Proofs: []string{"a\nb"}},
	} {
		if _, err := credits.Save(ctx, 1, "", draft); !errors.Is(err, ErrCreditInvalid) {
			t.Fatalf("%+v: %v", draft, err)
		}
	}
	if store.calls != calls {
		t.Fatal("invalid drafts reached the store")
	}
}
