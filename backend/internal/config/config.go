package config

import (
	"errors"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Config struct {
	Directorate      map[int64]bool
	HTTPAddr         string
	Database         *pgxpool.Config
	CheckinSecret    string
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

	if os.Getenv("ITAM_LOCAL_POSTGRES") == "1" {
		if !localPostgresHost(database.ConnConfig.Host) {
			return Config{}, errors.New("native operations require local PostgreSQL (loopback or Unix socket)")
		}
		for _, fallback := range database.ConnConfig.Fallbacks {
			if !localPostgresHost(fallback.Host) {
				return Config{}, errors.New("native operations cannot use a remote PostgreSQL fallback")
			}
		}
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
	allowed := make(map[int64]bool)
	if raw := strings.TrimSpace(os.Getenv("DIRECTORATE_TELEGRAM_IDS")); raw != "" {
		for _, part := range strings.Split(raw, ",") {
			id, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64)
			if err != nil || id < 1 || id > 4503599627370496 {
				return Config{}, errors.New("invalid DIRECTORATE_TELEGRAM_IDS")
			}
			allowed[id] = true
		}
	}
	secret := os.Getenv("CHECKIN_SECRET")
	if secret == "" {
		secret = os.Getenv("TELEGRAM_BOT_TOKEN")
	} else if len(strings.TrimSpace(secret)) < 32 {
		return Config{}, errors.New("CHECKIN_SECRET requires at least 32 characters")
	}
	return Config{
		CheckinSecret:    secret,
		Directorate:      allowed,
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

func localPostgresHost(host string) bool {
	return host == "localhost" || strings.HasPrefix(host, "/") || net.ParseIP(host).IsLoopback()
}
