package domain

import (
	"errors"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	ErrUnknownInterest   = errors.New("unknown interest")
	ErrUnknownInstitute  = errors.New("unknown institute")
	ErrInvalidGroup      = errors.New("invalid academic group")
	ErrInvalidUniversity = errors.New("invalid university")
)

// Как в расписании МИСИС (@misis_sch_bot): БИВТ-25-4-8, БПМ-26-6-4; у магистратуры бывает один номер — МПМ-26-1.
var groupPattern = regexp.MustCompile(`^[А-ЯЁ]{2,6}-[0-9]{2}-[0-9]{1,3}(-[0-9]{1,3})?$`)

type Institute struct {
	ID    string
	Short string
	Title string
}

type OnboardingStep string

const (
	OnboardingWelcome   OnboardingStep = "welcome"
	OnboardingInterests OnboardingStep = "interests"
	OnboardingDone      OnboardingStep = "done"
)

type Education struct {
	FromMisis  bool
	University string
	Institute  *Institute
	Group      string
}

// EducationUpdate preserves academic fields omitted by existing clients.
type EducationUpdate struct {
	FromMisis   bool
	University  string
	InstituteID *string
	Group       *string
}

func (e EducationUpdate) Normalize() (EducationUpdate, error) {
	e.University = strings.TrimSpace(e.University)
	if strings.ContainsRune(e.University, 0) || utf8.RuneCountInString(e.University) > 120 {
		return EducationUpdate{}, ErrInvalidUniversity
	}
	if !e.FromMisis {
		empty := ""
		return EducationUpdate{University: e.University, InstituteID: &empty, Group: &empty}, nil
	}
	e.University = ""
	if e.InstituteID != nil && strings.ContainsRune(*e.InstituteID, 0) {
		return EducationUpdate{}, ErrUnknownInstitute
	}
	if e.Group != nil {
		group := normalizeGroup(*e.Group)
		if group != "" && !groupPattern.MatchString(group) {
			return EducationUpdate{}, ErrInvalidGroup
		}
		e.Group = &group
	}
	return e, nil
}

func normalizeGroup(value string) string {
	// Match the separators accepted by the frontend form.
	value = strings.TrimFunc(value, groupSpace)
	var group strings.Builder
	separator := false
	for _, r := range value {
		if groupSpace(r) || strings.ContainsRune("-–—_", r) {
			if !separator {
				group.WriteByte('-')
			}
			separator = true
		} else {
			group.WriteRune(unicode.ToUpper(r))
			separator = false
		}
	}
	return group.String()
}

func groupSpace(r rune) bool {
	return (unicode.IsSpace(r) && r != '\u0085') || r == '\ufeff'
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
