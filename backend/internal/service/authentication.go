package service

import (
	"strings"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
)

const maxCredentialSize = 16 << 10

type telegramVerifier interface {
	VerifyInitData(string, time.Time) (domain.Identity, error)
}

type devVerifier interface {
	VerifyDevToken(string, time.Time) (domain.Identity, error)
}

type Authenticator struct {
	telegram telegramVerifier
	dev      devVerifier
}

func NewAuthenticator(telegram telegramVerifier, dev devVerifier) Authenticator {
	return Authenticator{telegram: telegram, dev: dev}
}

// Authenticate resolves credentials without reading or creating a profile.
func (a Authenticator) Authenticate(header string, now time.Time) (domain.Identity, error) {
	scheme, credential, ok := strings.Cut(header, " ")
	if !ok || credential == "" || len(credential) > maxCredentialSize {
		return domain.Identity{}, domain.ErrAuthInvalid
	}
	switch {
	case strings.EqualFold(scheme, "tma") && a.telegram != nil:
		return a.telegram.VerifyInitData(credential, now)
	case strings.EqualFold(scheme, "dev") && a.dev != nil:
		return a.dev.VerifyDevToken(credential, now)
	default:
		return domain.Identity{}, domain.ErrAuthInvalid
	}
}
