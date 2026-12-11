package config

import (
	"errors"
	"os"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Config struct {
	HTTPAddr         string
	Database         *pgxpool.Config
	TelegramBotToken string
	DevAuthToken     string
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
	return Config{
		HTTPAddr:         addr,
		Database:         database,
		TelegramBotToken: os.Getenv("TELEGRAM_BOT_TOKEN"),
		DevAuthToken:     devToken,
	}, nil
}
