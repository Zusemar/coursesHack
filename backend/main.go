package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/config"
	"github.com/Zusemar/coursesHack/backend/internal/importer"
	"github.com/Zusemar/coursesHack/backend/internal/repository/postgres"
	"github.com/Zusemar/coursesHack/backend/internal/service"
	"github.com/Zusemar/coursesHack/backend/internal/telegram"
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

const usage = "usage: itam-api [checkin-create -session ID [-ttl 20m] [-output checkin.png]|checkin-list [SESSION]|catalog-counts|analytics-export FROM TO [--demo]|expire-internships|migrate|seed-catalog|notify-preview|notify-once|import-events -source NAME FILE]"

func run(ctx context.Context, args []string) error {
	command := ""
	if len(args) >= 1 {
		command = args[0]
	}
	switch {
	case command == "checkin-create", command == "checkin-list" && len(args) <= 2, command == "import-events", command == "analytics-export" && (len(args) == 3 || len(args) == 4 && args[3] == "--demo"):
	case len(args) > 1:
		return errors.New(usage)
	case command == "expire-internships", command == "catalog-counts", command == "", command == "migrate", command == "seed-catalog", command == "notify-preview", command == "notify-once":
	default:
		return errors.New(usage)
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	switch command {
	case "checkin-create":
		return runCheckin(ctx, cfg, args[1:])
	case "checkin-list", "catalog-counts":
		return runCatalogOperation(ctx, cfg, command, args[1:])
	case "analytics-export":
		window, err := service.ParseReportWindow(args[1], args[2], moscow)
		if err != nil {
			return err
		}
		pool, err := pgxpool.NewWithConfig(ctx, cfg.Database)
		if err != nil {
			return err
		}
		defer pool.Close()
		window.Demo = len(args) == 4
		data, err := window.CSV(ctx, postgres.NewCatalogRepository(pool))
		if err != nil {
			return err
		}
		_, err = os.Stdout.Write(data)
		return err
	case "expire-internships":
		pool, err := pgxpool.NewWithConfig(ctx, cfg.Database)
		if err != nil {
			return err
		}
		defer pool.Close()
		n, err := postgres.NewExternalImportRepository(pool).ExpireInternships(ctx, time.Now())
		if err == nil {
			fmt.Printf("unpublished %d internships\n", n)
		}
		return err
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
	case "import-events":
		return runImport(ctx, cfg, args[1:])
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
	if os.Getenv("ANALYTICS_POLLING") == "on" && cfg.TelegramBotToken != "" && len(cfg.Directorate) > 0 {
		commands, stop := context.WithCancel(ctx)
		done := make(chan struct{})
		go func() {
			defer close(done)
			telegram.NewBot(cfg.TelegramBotToken, "").PollAnalytics(commands, postgres.NewCatalogRepository(pool), cfg.Directorate, moscow)
		}()
		defer func() { stop(); <-done }()
	}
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

// runImport stores events of one allowed source as external cards. New cards stay unpublished
// unless -publish is given, so a person can review them first.
func runImport(ctx context.Context, cfg config.Config, args []string) error {
	flags := flag.NewFlagSet("import-events", flag.ContinueOnError)
	source := flags.String("source", "", "source name shown on the card, required")
	format := flags.String("format", "", "ics or json; by default from the file extension")
	kind := flags.String("kind", "meetup", "default kind: hackathon, meetup or internship")
	reopen := flags.String("reopen-id", "", "explicitly approve one newer dated intake with -publish")
	publish := flags.Bool("publish", false, "publish new cards immediately")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *reopen != "" && !*publish {
		return errors.New("-reopen-id requires -publish")
	}
	if flags.NArg() != 1 || *source == "" {
		return errors.New("usage: itam-api import-events -source NAME [-format ics|json] [-kind meetup] [-publish] FILE")
	}
	path := flags.Arg(0)
	if *format == "" {
		*format = strings.TrimPrefix(strings.ToLower(filepath.Ext(path)), ".")
	}
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	var events []service.RawEvent
	switch *format {
	case "ics":
		events, err = importer.ParseICS(file, moscow)
	case "json":
		events, err = importer.ParseJSON(file)
	default:
		return errors.New("format must be ics or json")
	}
	if err != nil {
		return err
	}

	pool, err := pgxpool.NewWithConfig(ctx, cfg.Database)
	if err != nil {
		return fmt.Errorf("create PostgreSQL pool: %w", err)
	}
	defer pool.Close()
	now := time.Now()
	repository := postgres.NewExternalImportRepository(pool)
	results, err := service.NewExternalImporter(repository).Import(ctx, events, service.ImportOptions{
		ReopenID: *reopen, Source: *source, DefaultKind: *kind, Publish: *publish, Now: now,
	})
	counts := map[service.ImportOutcome]int{}
	for _, r := range results {
		counts[r.Outcome]++
		line := fmt.Sprintf("%-9s %-17s %s", r.Outcome, r.ActivityID, r.Title)
		if r.Reason != "" {
			line += " — " + r.Reason
		}
		fmt.Println(line)
	}
	fmt.Printf("created %d, updated %d, unchanged %d, duplicates %d, rejected %d, withdrawn %d\n",
		counts[service.ImportCreated], counts[service.ImportUpdated], counts[service.ImportUnchanged],
		counts[service.ImportDuplicate], counts[service.ImportRejected], counts[service.ImportWithdrawn])
	if *publish {
		published, countErr := repository.CountPublishedAt(ctx, strings.Join(strings.Fields(*source), " "), now)
		if countErr == nil {
			fmt.Printf("published %d\n", published)
		}
		err = errors.Join(err, countErr)
	}
	if !*publish && counts[service.ImportCreated] > 0 {
		fmt.Println("new cards are unpublished; rerun with -publish after review")
	}
	return err
}
