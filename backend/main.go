package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/config"
	"github.com/Zusemar/coursesHack/backend/internal/repository/postgres"
	"github.com/Zusemar/coursesHack/backend/migrations"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, os.Args[1:]); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) > 1 || (len(args) == 1 && args[0] != "migrate" && args[0] != "seed-catalog") {
		return errors.New("usage: itam-api [migrate|seed-catalog]")
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if len(args) == 1 {
		if args[0] == "migrate" {
			return migrations.Up(ctx, cfg.Database.ConnConfig)
		}
		conn, err := pgx.ConnectConfig(ctx, cfg.Database.ConnConfig)
		if err != nil {
			return fmt.Errorf("connect to PostgreSQL for catalog seed: %w", err)
		}
		defer conn.Close(ctx)
		return postgres.SeedDemo(ctx, conn)
	}

	startupCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(startupCtx, cfg.Database)
	if err != nil {
		return fmt.Errorf("create PostgreSQL pool: %w", err)
	}
	defer pool.Close()

	if err := pool.Ping(startupCtx); err != nil {
		return fmt.Errorf("connect to PostgreSQL: %w", err)
	}

	cancel()
	return serve(ctx, newHTTPServer(cfg, pool))
}
