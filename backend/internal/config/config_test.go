package config

import (
	"strings"
	"testing"
	"time"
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

func TestNotificationsConfiguration(t *testing.T) {
	for _, tc := range []struct {
		name, enabled, interval, appURL string
		want                            Notifications
		wantError                       bool
	}{
		{name: "defaults", want: Notifications{Enabled: true, Interval: time.Minute}},
		{name: "off", enabled: "off", want: Notifications{Interval: time.Minute}},
		{name: "custom interval and app link", enabled: "on", interval: "30s", appURL: "https://t.me/coursesHack_ITAMBot/app/",
			want: Notifications{Enabled: true, Interval: 30 * time.Second, AppURL: "https://t.me/coursesHack_ITAMBot/app"}},
		{name: "bad switch", enabled: "yes", wantError: true},
		{name: "too short interval", interval: "1s", wantError: true},
		{name: "not a duration", interval: "5", wantError: true},
		{name: "foreign host", appURL: "https://example.com/bot/app", wantError: true},
		{name: "plain HTTP", appURL: "http://t.me/bot/app", wantError: true},
		{name: "with query", appURL: "https://t.me/bot/app?startapp=x", wantError: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("DATABASE_URL", "postgres://itam@localhost/itam")
			t.Setenv("NOTIFICATIONS", tc.enabled)
			t.Setenv("NOTIFICATIONS_INTERVAL", tc.interval)
			t.Setenv("MINI_APP_URL", tc.appURL)
			got, err := Load()
			if tc.wantError {
				if err == nil {
					t.Fatal("expected a configuration error")
				}
				return
			}
			if err != nil || got.Notifications != tc.want {
				t.Fatalf("got %+v, %v; want %+v", got.Notifications, err, tc.want)
			}
		})
	}
}

func TestDirectorateIDs(t *testing.T) {
	t.Setenv("PGDATABASE", "itam")
	for raw, want := range map[string]int{"": 0, "12, 34,12": 2, "0": -1, "12,bad": -1, "12,": -1} {
		t.Setenv("DIRECTORATE_TELEGRAM_IDS", raw)
		cfg, err := Load()
		if (err != nil) != (want < 0) || err == nil && len(cfg.Directorate) != want {
			t.Errorf("%q: %v %v", raw, cfg.Directorate, err)
		}
	}
}

func TestCheckinSecret(t *testing.T) {
	t.Setenv("PGDATABASE", "testing")
	t.Setenv("CHECKIN_SECRET", "")
	t.Setenv("TELEGRAM_BOT_TOKEN", "test-bot")
	cfg, err := Load()
	if err != nil || cfg.CheckinSecret != "test-bot" {
		t.Fatal("missing fallback")
	}
	t.Setenv("CHECKIN_SECRET", "short")
	if _, err = Load(); err == nil {
		t.Fatal("accepted weak key")
	}
	key := strings.Repeat("x", 32)
	t.Setenv("CHECKIN_SECRET", key)
	if cfg, err = Load(); err != nil || cfg.CheckinSecret != key {
		t.Fatal("missing dedicated key")
	}
}

func TestNativeOperationsRejectRemotePostgres(t *testing.T) {
	t.Setenv("ITAM_LOCAL_POSTGRES", "1")
	t.Setenv("DATABASE_URL", "postgres://operator@127.0.0.1/itam?sslmode=disable")
	if _, err := Load(); err != nil {
		t.Fatalf("loopback: %v", err)
	}
	for _, hosts := range []string{"database.example", "127.0.0.1,database.example"} {
		t.Setenv("DATABASE_URL", "postgres://operator@"+hosts+"/itam?sslmode=disable")
		if _, err := Load(); err == nil {
			t.Fatalf("accepted remote host in %s", hosts)
		}
	}
}
