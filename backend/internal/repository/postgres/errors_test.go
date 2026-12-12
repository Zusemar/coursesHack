package postgres

import (
	"context"
	"errors"
	"testing"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
	"github.com/Zusemar/coursesHack/backend/internal/service"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestProfileError(t *testing.T) {
	for _, test := range []struct {
		name        string
		err         error
		unavailable bool
	}{
		{name: "success"},
		{name: "timeout", err: context.DeadlineExceeded, unavailable: true},
		{name: "connection", err: &pgconn.PgError{Code: "08006"}, unavailable: true},
		{name: "shutdown", err: &pgconn.PgError{Code: "57P01"}, unavailable: true},
		{name: "unexpected", err: &pgconn.PgError{Code: "23514"}},
		{name: "unknown interest", err: domain.ErrUnknownInterest},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := profileError(test.err)
			if !errors.Is(got, test.err) || errors.Is(got, service.ErrProfileUnavailable) != test.unavailable {
				t.Fatalf("profileError(%v) = %v, want original cause and unavailable=%t", test.err, got, test.unavailable)
			}
		})
	}
}
