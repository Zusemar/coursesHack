package httpapi

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
	"github.com/Zusemar/coursesHack/backend/internal/repository/postgres"
	"github.com/Zusemar/coursesHack/backend/internal/service"
	"github.com/jackc/pgx/v5/pgxpool"
)

const statsPath = "/api/me/stats"

func TestStatsRequestValidation(t *testing.T) {
	router := NewRouter(nil, nil, nil, nil, nil, testAuthenticator(testBotToken, ""), WithStats(nil))
	header := signedIdentity(domain.Identity{ID: 1, FirstName: "Тест"}, time.Now())
	requireAPIError(t, profileRequest(router, "GET", statsPath, "", ""), 401, "AUTH_REQUIRED")
	requireAPIError(t, profileRequest(router, "GET", statsPath, "", "", "tma invalid"), 401, "AUTH_INVALID")
	for _, query := range []string{"period=", "period=week", "period=month&period=all", "period=month&userId=1", "userId=1", "%zz"} {
		requireAPIError(t, profileRequest(router, "GET", statsPath+"?"+query, "", "", header), 400, "INVALID_ARGUMENT")
	}
	requireAPIError(t, profileRequest(router, "GET", statsPath, "application/json", "{}", header), 400, "INVALID_ARGUMENT")
}

func TestPostgresStats(t *testing.T) {
	cfg := postgresTestConfig(t, "HOME_TEST_DATABASE_URL", "stats_test")
	ctx := context.Background()
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if _, err := pool.Exec(ctx, statsFixture); err != nil {
		t.Fatal(err)
	}
	moscow, _ := time.LoadLocation("Europe/Moscow")
	repository := postgres.NewCatalogRepository(pool)
	router := NewRouter(pool.Ping, nil, nil, newTestProfile(pool), nil, testAuthenticator(testBotToken, ""),
		WithStats(service.NewWrapped(repository, moscow)))
	alice := signedIdentity(domain.Identity{ID: 3001, FirstName: "Алиса"}, time.Now())
	bob := signedIdentity(domain.Identity{ID: 3002, FirstName: "Борис"}, time.Now())
	stranger := signedIdentity(domain.Identity{ID: 3999, FirstName: "Гость"}, time.Now())

	get := func(header, query string) statsResponse {
		t.Helper()
		path := statsPath
		if query != "" {
			path += "?" + query
		}
		resp := profileRequest(router, "GET", path, "", "", header)
		if resp.Code != 200 {
			t.Fatalf("GET %s: HTTP %d: %s", path, resp.Code, resp.Body)
		}
		if resp.Header().Get("Cache-Control") != "private, no-store" {
			t.Fatal("personal stats must not be cached")
		}
		var result statsResponse
		if err := json.Unmarshal(resp.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		return result
	}

	t.Run("user without a stored profile gets an empty summary", func(t *testing.T) {
		got := get(stranger, "")
		if got.Period != "semester" || got.Registrations+got.Courses+got.Saves != 0 || got.TopTopic != nil ||
			got.ByTopic == nil || got.ByKind == nil || got.Interests == nil || got.IsDemo {
			t.Fatalf("empty summary: %+v", got)
		}
	})

	t.Run("current actions by period and owner", func(t *testing.T) {
		all := get(alice, "period=all")
		if all.Registrations != 1 || all.Courses != 1 || all.Saves != 2 {
			t.Fatalf("alice all: %+v", all)
		}
		if all.TopTopic == nil || *all.TopTopic != "Дизайн" || len(all.ByTopic) != 2 || all.ByTopic[0].Count != 2 {
			t.Fatalf("alice topics: %+v", all.ByTopic)
		}
		if len(all.Interests) != 1 || all.Interests[0] != "Дизайн" || !all.DemoContent || all.IsDemo {
			t.Fatalf("alice flags: %+v", all)
		}
		// The old plan was saved 400 days ago: outside the month and the heatmap.
		month := get(alice, "period=month")
		if month.Saves != 1 || month.Registrations != 1 || month.Courses != 1 {
			t.Fatalf("alice month: %+v", month)
		}
		total := 0
		for _, n := range month.Heatmap.Days {
			total += n
		}
		if total != 3 || month.Heatmap.Weeks != service.StatsHeatmapWeeks {
			t.Fatalf("heatmap: %+v", month.Heatmap)
		}

		other := get(bob, "period=all")
		if other.Registrations != 0 || other.Saves != 1 || other.Courses != 0 || other.DemoContent {
			t.Fatalf("bob must see only his own plan: %+v", other)
		}
	})

	t.Run("cancelled registration is not counted", func(t *testing.T) {
		if _, err := pool.Exec(ctx, "DELETE FROM registrations WHERE user_id = 3001"); err != nil {
			t.Fatal(err)
		}
		if got := get(alice, "period=all"); got.Registrations != 0 || got.Saves != 2 {
			t.Fatalf("after cancel: %+v", got)
		}
	})
}

const statsFixture = `
INSERT INTO courses (id, title, about, art, color, topic, published_at, enrollment_open)
VALUES ('ui', 'UI', '', 'arc', 'mint', 'Дизайн', now(), true);

INSERT INTO activities (id, kind, title, description, eyebrow, series, poster_number,
                        art, color, organizer, topic, published_at, registration_enabled, is_demo)
VALUES ('figma', 'meetup', 'Figma', '', '', '', '01', 'arc', 'mint', 'ITAM', 'Дизайн', now(), true, true),
       ('go-hack', 'hackathon', 'Go', '', '', '', '02', 'arc', 'mint', 'ITAM', 'Go', now(), true, false),
       ('old', 'meetup', 'Old', '', '', '', '03', 'arc', 'mint', 'ITAM', 'Go', now(), false, false);

INSERT INTO users (telegram_id, first_name, telegram_auth_date, created_at)
VALUES (3001, 'Алиса', now(), now() - interval '500 days'),
       (3002, 'Борис', now(), now());

INSERT INTO user_interests (user_id, interest_id) VALUES (3001, 'design');

INSERT INTO registrations (user_id, activity_id, created_at) VALUES (3001, 'figma', now());
INSERT INTO course_enrollments (user_id, course_id, created_at) VALUES (3001, 'ui', now());
INSERT INTO saved_activities (user_id, activity_id, saved_at)
VALUES (3001, 'figma', now()), (3001, 'old', now() - interval '400 days'), (3002, 'go-hack', now());
`
