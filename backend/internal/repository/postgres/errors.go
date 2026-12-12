package postgres

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"

	"github.com/Zusemar/coursesHack/backend/internal/service"
	"github.com/jackc/pgx/v5/pgconn"
)

func profileError(err error) error {
	return markUnavailable(err, service.ErrProfileUnavailable)
}

func participationError(operation string, err error) error {
	return operationError(operation, err, service.ErrParticipationUnavailable)
}

func catalogError(operation string, err error) error {
	return operationError(operation, err, service.ErrCatalogUnavailable)
}

func operationError(operation string, err, unavailable error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", operation, markUnavailable(err, unavailable))
}

func markUnavailable(err, unavailable error) error {
	if isUnavailable(err) {
		return errors.Join(unavailable, err)
	}
	return err
}

func isUnavailable(err error) bool {
	var pgErr *pgconn.PgError
	var netErr net.Error
	var connectErr *pgconn.ConnectError
	return errors.Is(err, context.DeadlineExceeded) || errors.As(err, &netErr) ||
		errors.As(err, &connectErr) || pgconn.SafeToRetry(err) ||
		(errors.As(err, &pgErr) && (strings.HasPrefix(pgErr.Code, "08") ||
			pgErr.Code == "57P01" || pgErr.Code == "57P02" || pgErr.Code == "57P03" || pgErr.Code == "53300"))
}
