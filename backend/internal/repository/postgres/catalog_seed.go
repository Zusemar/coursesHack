package postgres

import (
	"context"
	_ "embed"
	"fmt"

	"github.com/jackc/pgx/v5"
)

//go:embed demo.sql
var demoSQL string

func SeedDemo(ctx context.Context, conn *pgx.Conn) error {
	err := pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, demoSQL)
		return err
	})
	if err != nil {
		return fmt.Errorf("seed demo catalog: %w", err)
	}
	return nil
}
