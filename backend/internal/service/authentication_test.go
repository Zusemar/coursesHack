package service

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
)

type telegramVerification func(string, time.Time) (domain.Identity, error)

func (verify telegramVerification) VerifyInitData(data string, now time.Time) (domain.Identity, error) {
	return verify(data, now)
}

type developmentVerification func(string, time.Time) (domain.Identity, error)

func (verify developmentVerification) VerifyDevToken(token string, now time.Time) (domain.Identity, error) {
	return verify(token, now)
}

func TestAuthenticatorDispatchesAndPreservesExpiry(t *testing.T) {
	now := time.Unix(1797000000, 0)
	telegram := telegramVerification(func(data string, at time.Time) (domain.Identity, error) {
		if data != "signed" || !at.Equal(now) {
			t.Fatalf("unexpected Telegram credentials or time")
		}
		return domain.Identity{}, domain.ErrAuthExpired
	})
	dev := developmentVerification(func(token string, at time.Time) (domain.Identity, error) {
		if token != "local" || !at.Equal(now) {
			t.Fatalf("unexpected development credentials or time")
		}
		return domain.Identity{ID: domain.DevIdentityID}, nil
	})
	authenticate := NewAuthenticator(telegram, dev)
	if _, err := authenticate.Authenticate("TmA signed", now); !errors.Is(err, domain.ErrAuthExpired) {
		t.Fatalf("expected expiry, got %v", err)
	}
	if identity, err := authenticate.Authenticate("DEV local", now); err != nil || identity.ID != domain.DevIdentityID {
		t.Fatalf("development identity: %+v, %v", identity, err)
	}
	for _, header := range []string{"", "tma ", "bearer signed", "tma " + strings.Repeat("x", maxCredentialSize+1)} {
		if identity, err := authenticate.Authenticate(header, now); !errors.Is(err, domain.ErrAuthInvalid) || identity.ID != 0 {
			t.Fatalf("malformed credentials accepted: %+v, %v", identity, err)
		}
	}
}
