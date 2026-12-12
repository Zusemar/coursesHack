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

const usage = "usage: itam-api [migrate|seed-catalog|notify-preview|notify-once]"

func run(ctx context.Context, args []string) error {
	command := ""
	if len(args) == 1 {
		command = args[0]
	}
	switch {
	case len(args) > 1:
		return errors.New(usage)
	case command == "", command == "migrate", command == "seed-catalog", command == "notify-preview", command == "notify-once":
	default:
		return errors.New(usage)
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	switch command {
	case "migrate":
		return migrations.Up(ctx, cfg.Database.ConnConfig)
	case "seed-catalog":
		conn, err := pgx.ConnectConfig(ctx, cfg.Database.ConnConfig)
		if err != nil {
			return fmt.Errorf("connect to PostgreSQL for catalog seed: %w", err)
		}
		defer conn.Close(ctx)
		return postgres.SeedDemo(ctx, conn)
	case "notify-preview", "notify-once":
		return runNotifications(ctx, cfg, command == "notify-once")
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
	if notificationsAvailable(cfg) {
		workerCtx, stopWorker := context.WithCancel(ctx)
		done := make(chan struct{})
		go func() {
			defer close(done)
			newNotifier(cfg, pool).Run(workerCtx, cfg.Notifications.Interval)
		}()
		// The worker stops before the pool closes.
		defer func() { stopWorker(); <-done }()
		log.Printf("notifications: worker every %s", cfg.Notifications.Interval)
	} else {
		log.Print("notifications: worker off (set TELEGRAM_BOT_TOKEN and NOTIFICATIONS=on)")
	}
	return serve(ctx, newHTTPServer(cfg, pool))
}

// runNotifications prints planned messages (preview, nothing stored) or plans and sends them once.
func runNotifications(ctx context.Context, cfg config.Config, send bool) error {
	if send && cfg.TelegramBotToken == "" {
		return errors.New("notify-once requires TELEGRAM_BOT_TOKEN")
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg.Database)
	if err != nil {
		return fmt.Errorf("create PostgreSQL pool: %w", err)
	}
	defer pool.Close()
	notifier := newNotifier(cfg, pool)
	if !send {
		planned, err := notifier.Preview(ctx)
		for _, n := range planned {
			fmt.Printf("user %d, %s, %s\n%s\n\n", n.UserID, n.Kind, n.Key, n.Text)
		}
		fmt.Printf("%d message(s) would be planned\n", len(planned))
		return err
	}
	planned, err := notifier.Plan(ctx)
	if err != nil {
		return err
	}
	sent, err := notifier.Deliver(ctx)
	fmt.Printf("checked %d message(s), repeats ignored; sent %d\n", len(planned), sent)
	return err
}
