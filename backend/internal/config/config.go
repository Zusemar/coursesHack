package config

import (
	"errors"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Config struct {
	HTTPAddr string
	Database *pgxpool.Config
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

	return Config{HTTPAddr: addr, Database: database}, nil
}
