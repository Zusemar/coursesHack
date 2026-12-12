package httpapi

import (
	"context"
	"errors"
	"github.com/Zusemar/coursesHack/backend/internal/domain"
	"net/http"
	"time"
)

type authenticator interface {
	Authenticate(string, time.Time) (domain.Identity, error)
}

type identityKey struct{}

func requestIdentity(ctx context.Context) domain.Identity {
	identity, _ := ctx.Value(identityKey{}).(domain.Identity)
	return identity
}

func authorize(verifier authenticator, required bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			headers := r.Header.Values("Authorization")
			if len(headers) == 0 && !required {
				next.ServeHTTP(w, r)
				return
			}
			w.Header().Set("Cache-Control", "private, no-store")
			if len(headers) == 0 {
				writeAPIError(w, http.StatusUnauthorized, "AUTH_REQUIRED", "Откройте Mini App в Telegram")
				return
			}
			if len(headers) != 1 || verifier == nil {
				writeAuthError(w, domain.ErrAuthInvalid)
				return
			}
			user, err := verifier.Authenticate(headers[0], time.Now())
			if err != nil {
				writeAuthError(w, err)
				return
			}
			ctx := context.WithValue(r.Context(), identityKey{}, user)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func writeAuthError(w http.ResponseWriter, err error) {
	if errors.Is(err, domain.ErrAuthExpired) {
		writeAPIError(w, http.StatusUnauthorized, "AUTH_EXPIRED", "Откройте Mini App заново")
		return
	}
	writeAPIError(w, http.StatusUnauthorized, "AUTH_INVALID", "Не удалось подтвердить вход")
}
