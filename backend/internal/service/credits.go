package service

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

var (
	ErrCreditsUnavailable = errors.New("credit applications unavailable")
	ErrCreditsForbidden   = errors.New("credit applications are for MISIS students")
	ErrCreditLocked       = errors.New("credit application is read-only")
	ErrCreditInvalid      = errors.New("invalid credit application")
	ErrCreditUnknownType  = errors.New("unknown credit type")
)

// CreditIncompleteError lists the fields a submission still lacks.
type CreditIncompleteError struct{ Missing []string }

func (e *CreditIncompleteError) Error() string {
	return "Заполните: " + strings.Join(e.Missing, ", ")
}

// CreditStatusLabels mirrors the frontend demo labels.
var CreditStatusLabels = map[string]string{
	"draft": "Черновик", "review": "На рассмотрении", "changes": "Нужны правки", "approved": "Принято", "rejected": "Отклонено",
}

const (
	creditSubmittedComment = "Заявка у комиссии. Ответ придёт сюда и в бот."
	maxCreditTitle         = 200
	maxCreditContribution  = 2000
	maxCreditProofs        = 10
	maxCreditProof         = 300
)

type CreditType struct {
	ID, Title, Hint string
}

type CreditOptions struct {
	Types                           []CreditType
	FromVisits, Competitions, Rules []string
}

type CreditApplication struct {
	ID                        string
	Type                      *string
	Competition, Result       string
	Contribution              string
	Proofs                    []string
	Semester, Status, Comment string
	CreatedAt, UpdatedAt      time.Time
	SubmittedAt               *time.Time
}

// CreditDraft is what the student sends; Status, Comment and Semester are set by the service.
type CreditDraft struct {
	Type                              *string
	Competition, Result, Contribution string
	Proofs                            []string
	Submit                            bool
	Status, Comment, Semester         string
}

type creditStore interface {
	CreditOptions(ctx context.Context, userID int64) (CreditOptions, error)
	CreditApplications(ctx context.Context, userID int64) ([]CreditApplication, error)
	CreditApplication(ctx context.Context, userID int64, id string) (CreditApplication, error)
	// SaveCreditApplication creates (empty id) or updates an editable application of a MISIS student.
	SaveCreditApplication(ctx context.Context, userID int64, id string, draft CreditDraft) (CreditApplication, error)
}

type Credits struct {
	store    creditStore
	location *time.Location
	now      func() time.Time
}

func NewCredits(store creditStore, location *time.Location) *Credits {
	return &Credits{store: store, location: location, now: time.Now}
}

func (s *Credits) Options(ctx context.Context, userID int64) (CreditOptions, error) {
	options, err := s.store.CreditOptions(ctx, userID)
	if err != nil {
		return options, err
	}
	options.Competitions = uniqueStrings(append(slices.Clone(options.FromVisits), options.Competitions...))
	return options, nil
}

func (s *Credits) List(ctx context.Context, userID int64) ([]CreditApplication, error) {
	return s.store.CreditApplications(ctx, userID)
}

func (s *Credits) Get(ctx context.Context, userID int64, id string) (CreditApplication, error) {
	return s.store.CreditApplication(ctx, userID, id)
}

// Save stores a draft or, with draft.Submit, sends a complete application to the commission.
func (s *Credits) Save(ctx context.Context, userID int64, id string, draft CreditDraft) (CreditApplication, error) {
	if draft.Type != nil {
		if *draft.Type = strings.TrimSpace(*draft.Type); *draft.Type == "" {
			draft.Type = nil
		}
	}
	draft.Competition = strings.TrimSpace(draft.Competition)
	draft.Result = strings.TrimSpace(draft.Result)
	draft.Contribution = strings.TrimSpace(draft.Contribution)
	proofs := make([]string, 0, len(draft.Proofs))
	for _, proof := range draft.Proofs {
		if proof = strings.TrimSpace(proof); proof != "" && !slices.Contains(proofs, proof) {
			proofs = append(proofs, proof)
		}
	}
	draft.Proofs = proofs
	if !creditText(draft.Competition, maxCreditTitle) || !creditText(draft.Result, maxCreditTitle) ||
		!creditText(draft.Contribution, maxCreditContribution) || len(proofs) > maxCreditProofs ||
		(draft.Type != nil && !creditText(*draft.Type, 100)) {
		return CreditApplication{}, ErrCreditInvalid
	}
	for _, proof := range proofs {
		if !creditText(proof, maxCreditProof) || strings.ContainsAny(proof, "\n\r") {
			return CreditApplication{}, ErrCreditInvalid
		}
	}
	draft.Status, draft.Comment = "draft", ""
	if draft.Submit {
		var missing []string
		if draft.Type == nil {
			missing = append(missing, "тип достижения")
		}
		if draft.Competition == "" {
			missing = append(missing, "соревнование")
		}
		if draft.Result == "" {
			missing = append(missing, "результат")
		}
		if len(proofs) == 0 {
			missing = append(missing, "подтверждение")
		}
		if len(missing) > 0 {
			return CreditApplication{}, &CreditIncompleteError{Missing: missing}
		}
		draft.Status, draft.Comment = "review", creditSubmittedComment
	}
	draft.Semester = Semester(s.now().In(s.location))
	return s.store.SaveCreditApplication(ctx, userID, id, draft)
}

// Semester names the academic term: September–January is autumn, February–August is spring.
func Semester(at time.Time) string {
	year, month := at.Year(), at.Month()
	switch {
	case month >= time.September:
		return "Осень " + strconv.Itoa(year)
	case month == time.January:
		return "Осень " + strconv.Itoa(year-1)
	default:
		return "Весна " + strconv.Itoa(year)
	}
}

func creditText(value string, limit int) bool {
	if !utf8.ValidString(value) || utf8.RuneCountInString(value) > limit {
		return false
	}
	return !strings.ContainsFunc(value, func(r rune) bool { return unicode.IsControl(r) && r != '\n' && r != '\t' })
}

func uniqueStrings(items []string) []string {
	result := make([]string, 0, len(items))
	for _, item := range items {
		if !slices.Contains(result, item) {
			result = append(result, item)
		}
	}
	return result
}
