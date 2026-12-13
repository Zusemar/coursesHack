package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/auth"
	"github.com/Zusemar/coursesHack/backend/internal/config"
	"github.com/Zusemar/coursesHack/backend/internal/httpapi"
	"github.com/Zusemar/coursesHack/backend/internal/repository/postgres"
	"github.com/Zusemar/coursesHack/backend/internal/service"
	"github.com/Zusemar/coursesHack/backend/internal/telegram"
	"github.com/jackc/pgx/v5/pgxpool"
)

var moscow = mustLoadLocation("Europe/Moscow")

func mustLoadLocation(name string) *time.Location {
	location, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return location
}

// Messages are sent only with a bot token and the worker switched on.
func notificationsAvailable(cfg config.Config) bool {
	return cfg.TelegramBotToken != "" && cfg.Notifications.Enabled
}

func newNotifier(cfg config.Config, pool *pgxpool.Pool) *service.Notifier {
	return service.NewNotifier(postgres.NewNotificationRepository(pool), telegram.NewBot(cfg.TelegramBotToken, ""), moscow, cfg.Notifications.AppURL)
}

func newHTTPServer(cfg config.Config, pool *pgxpool.Pool) *http.Server {
	verifier := service.NewAuthenticator(auth.NewTelegramVerifier(cfg.TelegramBotToken), auth.NewDevVerifier(cfg.DevAuthToken))
	profiles := service.NewProfile(postgres.NewProfileRepository(pool))
	actions := postgres.NewParticipationRepository(pool)
	participation := service.NewParticipation(actions)
	catalogRepository := postgres.NewCatalogRepository(pool)
	catalogReads := service.NewCatalog(catalogRepository)
	feed := service.NewStudentFeed(catalogRepository)
	wrapped := service.NewWrapped(catalogRepository, moscow)
	preferences := service.NewNotificationPreferences(postgres.NewNotificationRepository(pool), notificationsAvailable(cfg))
	return &http.Server{
		Addr: cfg.HTTPAddr,
		Handler: httpapi.NewRouter(pool.Ping, catalogReads, feed, profiles, participation, verifier,
			httpapi.WithHomework(catalogReads),
			httpapi.WithCheckins(service.NewCheckins(actions, cfg.CheckinSecret)),
			httpapi.WithAnalytics(catalogRepository, moscow, cfg.Directorate, telegram.NewBot(cfg.TelegramBotToken, "")),
			httpapi.WithStats(wrapped), httpapi.WithNotifications(preferences),
			httpapi.WithCredits(service.NewCredits(postgres.NewCreditRepository(pool), moscow)),
			httpapi.WithRequests(service.NewRequests(postgres.NewRequestRepository(pool), httpapi.Mentors()))),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}

func serve(ctx context.Context, server *http.Server) error {
	serverErr := make(chan error, 1)
	go func() {
		log.Printf("HTTP server listening on %s", server.Addr)
		serverErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		return fmt.Errorf("serve HTTP: %w", err)
	case <-ctx.Done():
		log.Print("shutting down HTTP server")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			_ = server.Close()
			return fmt.Errorf("shut down HTTP: %w", err)
		}
		if err := <-serverErr; !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve HTTP: %w", err)
		}
		return nil
	}
}
