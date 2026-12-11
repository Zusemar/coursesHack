package httpapi

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/auth"
)

type identityKey struct{}

func authorize(verifier auth.Verifier, required bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			headers := r.Header.Values("Authorization")
			if len(headers) == 0 && !required {
				next.ServeHTTP(w, r)
				return
			}
			w.Header().Set("Cache-Control", "private, no-store")
			switch len(headers) {
			case 0:
				writeAPIError(w, http.StatusUnauthorized, "AUTH_REQUIRED", "Откройте Mini App в Telegram")
			case 1:
				user, err := verifier.Verify(headers[0], time.Now())
				switch {
				case errors.Is(err, auth.ErrExpired):
					writeAPIError(w, http.StatusUnauthorized, "AUTH_EXPIRED", "Откройте Mini App заново")
				case err != nil:
					writeAPIError(w, http.StatusUnauthorized, "AUTH_INVALID", "Не удалось подтвердить вход")
				default:
					ctx := context.WithValue(r.Context(), identityKey{}, user)
					next.ServeHTTP(w, r.WithContext(ctx))
				}
			default:
				writeAPIError(w, http.StatusUnauthorized, "AUTH_INVALID", "Не удалось подтвердить вход")
			}
		})
	}
}
