package config

import (
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	t.Run("database URL and default HTTP address", func(t *testing.T) {
		t.Setenv("HTTP_ADDR", "")
		t.Setenv("DATABASE_URL", "postgres://app:local@localhost:5433/itam?sslmode=disable")
		t.Setenv("PGDATABASE", "other")

		cfg, err := Load()
		if err != nil {
			t.Fatal(err)
		}
		conn := cfg.Database.ConnConfig
		if cfg.HTTPAddr != ":8080" || conn.Database != "itam" || conn.Host != "localhost" || conn.Port != 5433 {
			t.Fatal("expected the default HTTP address and database settings from DATABASE_URL")
		}
	})

	t.Run("Compose environment", func(t *testing.T) {
		t.Setenv("HTTP_ADDR", "127.0.0.1:8090")
		t.Setenv("DATABASE_URL", "")
		t.Setenv("PGHOST", "db")
		t.Setenv("PGPORT", "5432")
		t.Setenv("PGDATABASE", "itam")
		t.Setenv("PGUSER", "app")
		t.Setenv("PGPASSWORD", "local")
		t.Setenv("PGSSLMODE", "disable")

		cfg, err := Load()
		if err != nil {
			t.Fatal(err)
		}
		conn := cfg.Database.ConnConfig
		if cfg.HTTPAddr != "127.0.0.1:8090" || conn.Database != "itam" || conn.Host != "db" ||
			conn.Port != 5432 || conn.User != "app" || conn.Password != "local" || conn.TLSConfig != nil {
			t.Fatal("expected HTTP and PostgreSQL settings from the environment")
		}
	})

	t.Run("missing database settings", func(t *testing.T) {
		t.Setenv("DATABASE_URL", "")
		t.Setenv("PGDATABASE", "")
		if _, err := Load(); err == nil {
			t.Fatal("expected an error for missing database settings")
		}
	})

	t.Run("invalid URL hides credentials", func(t *testing.T) {
		t.Setenv("DATABASE_URL", "postgres://app:secret-value@localhost:wrong/itam")
		_, err := Load()
		if err == nil || strings.Contains(err.Error(), "secret-value") {
			t.Fatal("expected a configuration error that does not include credentials")
		}
	})
}

func TestDevAuthConfiguration(t *testing.T) {
	const devToken = "local-test-only-0123456789abcdef"
	for _, tc := range []struct {
		name, appEnv, token string
		wantError           bool
	}{
		{"off by default", "", "", false},
		{"requires explicit development", "", devToken, true},
		{"production rejects dev token", "production", devToken, true},
		{"development with explicit token", "development", devToken, false},
		{"development can run without dev token", "development", "", false},
		{"reject short token", "development", "short", true},
		{"reject malformed environment", "prd", devToken, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("DATABASE_URL", "postgres://itam@localhost/itam")
			t.Setenv("APP_ENV", tc.appEnv)
			t.Setenv("DEV_AUTH_TOKEN", tc.token)
			got, err := Load()
			if tc.wantError {
				if err == nil || strings.Contains(err.Error(), tc.token) {
					t.Fatal("expected configuration error without the dev token")
				}
			} else if err != nil || got.DevAuthToken != tc.token {
				t.Fatal("unexpected development authorization configuration")
			}
		})
	}
}
