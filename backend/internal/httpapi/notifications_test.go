package httpapi

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
	"github.com/Zusemar/coursesHack/backend/internal/repository/postgres"
	"github.com/Zusemar/coursesHack/backend/internal/service"
	"github.com/jackc/pgx/v5/pgxpool"
)

const notificationsPath = "/api/me/notifications"

func TestNotificationsRequestValidation(t *testing.T) {
	router := NewRouter(nil, nil, nil, nil, nil, testAuthenticator(testBotToken, ""), WithNotifications(nil))
	header := signedIdentity(domain.Identity{ID: 1, FirstName: "Тест"}, time.Now())
	requireAPIError(t, profileRequest(router, "GET", notificationsPath, "", ""), 401, "AUTH_REQUIRED")
	requireAPIError(t, profileRequest(router, "PUT", notificationsPath, "application/json", `{"enabled":true}`), 401, "AUTH_REQUIRED")
	requireAPIError(t, profileRequest(router, "GET", notificationsPath+"?userId=1", "", "", header), 400, "INVALID_ARGUMENT")
	requireAPIError(t, profileRequest(router, "PUT", notificationsPath, "text/plain", "true", header), 415, "UNSUPPORTED_MEDIA_TYPE")
	for _, body := range []string{`{}`, `{"enabled":"yes"}`, `{"enabled":true,"userId":2}`, `{"enabled":true} {}`, `null`} {
		requireAPIError(t, profileRequest(router, "PUT", notificationsPath, "application/json", body, header), 400, "INVALID_ARGUMENT")
	}
}

type recordingSender struct {
	mu   sync.Mutex
	sent map[int64][]string
}

func (s *recordingSender) Send(_ context.Context, chatID int64, text, _ string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sent[chatID] = append(s.sent[chatID], text)
	return nil
}

func TestPostgresNotifications(t *testing.T) {
	cfg := postgresTestConfig(t, "HOME_TEST_DATABASE_URL", "notifications_test")
	ctx := context.Background()
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if _, err := pool.Exec(ctx, notificationsFixture); err != nil {
		t.Fatal(err)
	}
	moscow, _ := time.LoadLocation("Europe/Moscow")
	repository := postgres.NewNotificationRepository(pool)
	router := NewRouter(pool.Ping, nil, nil, newTestProfile(pool), nil, testAuthenticator(testBotToken, ""),
		WithNotifications(service.NewNotificationPreferences(repository, true)))
	sender := &recordingSender{sent: map[int64][]string{}}
	notifier := service.NewNotifier(repository, sender, moscow, "https://t.me/bot/app")
	alice := signedIdentity(domain.Identity{ID: 4001, FirstName: "Алиса"}, time.Now())
	bob := signedIdentity(domain.Identity{ID: 4002, FirstName: "Борис"}, time.Now())

	settings := func(method, header, body string) notificationSettingsResponse {
		t.Helper()
		contentType := ""
		if body != "" {
			contentType = "application/json"
		}
		resp := profileRequest(router, method, notificationsPath, contentType, body, header)
		if resp.Code != 200 || resp.Header().Get("Cache-Control") != "private, no-store" {
			t.Fatalf("%s settings: HTTP %d %s", method, resp.Code, resp.Body)
		}
		var result notificationSettingsResponse
		if err := json.Unmarshal(resp.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		return result
	}
	run := func() []service.Notification {
		t.Helper()
		planned, err := notifier.Plan(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := notifier.Deliver(ctx); err != nil {
			t.Fatal(err)
		}
		return planned
	}

	if got := settings("GET", alice, ""); got.Enabled || !got.Available || got.Recent == nil || len(got.Recent) != 0 {
		t.Fatalf("default settings: %+v", got)
	}
	if got := settings("PUT", alice, `{"enabled":true}`); !got.Enabled {
		t.Fatalf("enable: %+v", got)
	}
	// Bob registered too, but did not subscribe.
	if _, err := pool.Exec(ctx, `
		INSERT INTO users (telegram_id, first_name, telegram_auth_date) VALUES (4002, 'Борис', now());
		INSERT INTO registrations (user_id, activity_id) VALUES (4001, 'go-meetup'), (4002, 'go-meetup');
		INSERT INTO saved_activities (user_id, activity_id) VALUES (4001, 'hack');
		INSERT INTO user_interests (user_id, interest_id) VALUES (4001, 'go');
		UPDATE activities SET published_at = now() WHERE id = 'fresh';
	`); err != nil {
		t.Fatal(err)
	}

	t.Run("first run sends reminder, deadline and a new matching activity once", func(t *testing.T) {
		planned := run()
		kinds := map[string]int{}
		for _, n := range planned {
			kinds[n.Kind]++
		}
		if kinds[service.NotifyReminder] != 1 || kinds[service.NotifyDeadline] != 1 || kinds[service.NotifyNewActivity] != 1 || len(planned) != 3 {
			t.Fatalf("planned: %+v", planned)
		}
		if len(sender.sent[4001]) != 3 || len(sender.sent[4002]) != 0 {
			t.Fatalf("sent: %v", sender.sent)
		}
		if again := run(); len(again) != 3 || len(sender.sent[4001]) != 3 {
			t.Fatalf("repeat run must not resend: %d planned, %d sent", len(again), len(sender.sent[4001]))
		}
	})

	t.Run("room change is announced once with the new room", func(t *testing.T) {
		if _, err := pool.Exec(ctx, "UPDATE activity_sessions SET room = '512' WHERE id = 'go-meetup'"); err != nil {
			t.Fatal(err)
		}
		run()
		run()
		messages := sender.sent[4001]
		if len(messages) != 4 || !strings.Contains(messages[3], "ауд. 512 (было Б-1, ауд. 101)") {
			t.Fatalf("messages: %q", messages)
		}
	})

	t.Run("history and opt-out", func(t *testing.T) {
		got := settings("GET", alice, "")
		if len(got.Recent) != 4 || got.Recent[0].Kind != service.NotifyChange || got.Recent[0].Status != "sent" || got.Recent[0].SentAt == nil {
			t.Fatalf("recent: %+v", got.Recent)
		}
		if other := settings("GET", bob, ""); other.Enabled || len(other.Recent) != 0 {
			t.Fatalf("bob must not see alice's messages: %+v", other)
		}
		settings("PUT", alice, `{"enabled":false}`)
		if _, err := pool.Exec(ctx, "UPDATE activity_sessions SET room = '600' WHERE id = 'go-meetup'"); err != nil {
			t.Fatal(err)
		}
		if planned := run(); len(planned) != 0 || len(sender.sent[4001]) != 4 {
			t.Fatalf("unsubscribed user got %d planned, %d sent", len(planned), len(sender.sent[4001]))
		}
	})
}

const notificationsFixture = `
INSERT INTO activities (id, kind, title, description, eyebrow, series, poster_number,
                        art, color, organizer, external, source_name, topic, tags, published_at,
                        deadline_at, registration_enabled)
VALUES ('go-meetup', 'meetup', 'Go-митап', '', '', '', '01', 'arc', 'mint', 'ITAM', false, NULL, 'Backend', ARRAY['go'],
        now() - interval '10 days', NULL, true),
       ('hack', 'hackathon', 'Хакатон', '', '', '', '02', 'arc', 'mint', 'Партнёр', true, 'Партнёр', 'Go', ARRAY['go'],
        now() - interval '10 days', now() + interval '20 hours', false),
       ('fresh', 'meetup', 'Новый митап', '', '', '', '03', 'arc', 'mint', 'ITAM', false, NULL, 'Go', ARRAY['go'],
        now() + interval '1 day', NULL, false),
       ('stale', 'meetup', 'Старый митап', '', '', '', '04', 'arc', 'mint', 'ITAM', false, NULL, 'Go', ARRAY['go'],
        now() - interval '10 days', NULL, false);

INSERT INTO activity_sessions (id, activity_id, building, room, starts_at, ends_at)
VALUES ('go-meetup', 'go-meetup', 'Б-1', '101', now() + interval '5 hours', now() + interval '6 hours'),
       ('fresh', 'fresh', 'Б-1', '102', now() + interval '3 days', now() + interval '3 days 1 hour'),
       ('stale', 'stale', 'Б-1', '103', now() + interval '3 days', now() + interval '3 days 1 hour');
`
