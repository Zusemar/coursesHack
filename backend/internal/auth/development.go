package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
)

type DevVerifier struct {
	tokenHash []byte
}

func NewDevVerifier(token string) DevVerifier {
	var verifier DevVerifier
	if token != "" {
		hash := sha256.Sum256([]byte(token))
		verifier.tokenHash = hash[:]
	}
	return verifier
}

func (v DevVerifier) VerifyDevToken(token string, now time.Time) (domain.Identity, error) {
	if len(v.tokenHash) == 0 {
		return domain.Identity{}, domain.ErrAuthInvalid
	}
	hash := sha256.Sum256([]byte(token))
	if !hmac.Equal(hash[:], v.tokenHash) {
		return domain.Identity{}, domain.ErrAuthInvalid
	}
	return domain.Identity{ID: domain.DevIdentityID, FirstName: "Локальный", LastName: "профиль", AuthDate: now.UTC().Truncate(time.Second)}, nil
}
