package config

import (
	"errors"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Config struct {
	HTTPAddr         string
	Database         *pgxpool.Config
	TelegramBotToken string
	DevAuthToken     string
	Notifications    Notifications
}

func Load() (Config, error) {
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" && os.Getenv("PGDATABASE") == "" {
		return Config{}, errors.New("set DATABASE_URL or PGDATABASE")
	}

	database, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		// The driver's parse error may include the connection string.
		return Config{}, errors.New("invalid PostgreSQL connection configuration")
	}

	env := os.Getenv("APP_ENV")
	switch env {
	case "", "production", "development":
	default:
		return Config{}, errors.New("APP_ENV must be production or development")
	}
	devToken := os.Getenv("DEV_AUTH_TOKEN")
	if devToken != "" && (env != "development" || len(devToken) < 32 || strings.ContainsAny(devToken, " \t\r\n")) {
		return Config{}, errors.New("DEV_AUTH_TOKEN requires APP_ENV=development and at least 32 non-whitespace characters")
	}
	notifications, err := loadNotifications()
	if err != nil {
		return Config{}, err
	}
	return Config{
		HTTPAddr:         addr,
		Database:         database,
		TelegramBotToken: os.Getenv("TELEGRAM_BOT_TOKEN"),
		DevAuthToken:     devToken,
		Notifications:    notifications,
	}, nil
}

type Notifications struct {
	Enabled  bool          // the background worker; still requires TELEGRAM_BOT_TOKEN
	Interval time.Duration // planning and delivery period
	AppURL   string        // t.me Mini App link for message buttons, optional
}

func loadNotifications() (Notifications, error) {
	result := Notifications{Enabled: true, Interval: time.Minute}
	switch os.Getenv("NOTIFICATIONS") {
	case "", "on":
	case "off":
		result.Enabled = false
	default:
		return Notifications{}, errors.New("NOTIFICATIONS must be on or off")
	}
	if raw := os.Getenv("NOTIFICATIONS_INTERVAL"); raw != "" {
		interval, err := time.ParseDuration(raw)
		if err != nil || interval < 10*time.Second || interval > time.Hour {
			return Notifications{}, errors.New("NOTIFICATIONS_INTERVAL must be a duration from 10s to 1h")
		}
		result.Interval = interval
	}
	if raw := os.Getenv("MINI_APP_URL"); raw != "" {
		parsed, err := url.Parse(raw)
		if err != nil || parsed.Scheme != "https" || parsed.Host != "t.me" || parsed.RawQuery != "" || parsed.Fragment != "" ||
			len(strings.Split(strings.Trim(parsed.Path, "/"), "/")) != 2 {
			return Notifications{}, errors.New("MINI_APP_URL must look like https://t.me/<bot>/<app>")
		}
		result.AppURL = strings.TrimRight(raw, "/")
	}
	return result, nil
}
