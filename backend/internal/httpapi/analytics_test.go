package httpapi

import (
	"context"
	"encoding/csv"
	"strings"
	"testing"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
	"github.com/Zusemar/coursesHack/backend/internal/repository/postgres"
	"github.com/jackc/pgx/v5/pgxpool"
)

const exportPath = "/api/directorate/analytics/export"

func TestPostgresDirectorate(t *testing.T) {
	cfg := postgresTestConfig(t, "HOME_TEST_DATABASE_URL", "directorate")
	ctx := context.Background()
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	zone, err := time.LoadLocation("Europe/Moscow")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().In(zone)
	day := now.Format(time.DateOnly)
	path := exportPath + "?from=" + day + "&to=" + day
	staff := signedIdentity(domain.Identity{ID: 3001, FirstName: "Алиса"}, now)
	student := signedIdentity(domain.Identity{ID: 3002, FirstName: "Борис"}, now)
	router := NewRouter(nil, nil, nil, nil, nil, testAuthenticator(testBotToken, ""), WithAnalytics(postgres.NewCatalogRepository(pool), zone, map[int64]bool{3001: true}))
	requireAPIError(t, profileRequest(router, "GET", path, "", ""), 401, "AUTH_REQUIRED")
	requireAPIError(t, profileRequest(router, "GET", path, "", "", student), 403, "FORBIDDEN")
	for _, bad := range []string{path + "&from=" + day, path + "&userID=3002", exportPath + "?from=2026-01-01&to=2027-01-02", exportPath + "?from=2026-02-29&to=2026-02-01"} {
		requireAPIError(t, profileRequest(router, "GET", bad, "", "", staff), 400, "INVALID_ARGUMENT")
	}
	if _, err := pool.Exec(ctx, statsFixture+`
 UPDATE activities SET title=' =1+1;Test',capacity=3 WHERE id='go-hack';
 UPDATE activities SET kind='internship',external=true,external_url='https://example.com',source_name='Example' WHERE id='old';
 INSERT INTO registrations(user_id,activity_id,created_at) VALUES (3002,'go-hack',clock_timestamp());
 DELETE FROM registrations WHERE user_id=3002;
 INSERT INTO registrations(user_id,activity_id,created_at) VALUES (3002,'go-hack',clock_timestamp());
 DELETE FROM saved_activities WHERE user_id=3002;
 `); err != nil {
		t.Fatal(err)
	}
	for _, a := range []string{"view", "view", "outbound", "outbound"} {
		r := profileRequest(router, "POST", "/api/me/analytics/activity/old/"+a, "", "", student)
		if r.Code != 204 {
			t.Fatalf("signal %d %s", r.Code, r.Body.String())
		}
	}
	requireAPIError(t, profileRequest(router, "POST", "/api/me/analytics/activity/old/register", "", "", student), 400, "INVALID_ARGUMENT")
	var count int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM analytics_events WHERE action IN ('view','outbound')").Scan(&count); err != nil || count != 2 {
		t.Fatalf("signals %d %v", count, err)
	}
	res := profileRequest(router, "GET", path, "", "", staff)
	body := res.Body.String()
	if res.Code != 200 || !strings.HasPrefix(body, "\ufeff") || strings.Contains(body, "Алиса") || strings.Contains(body, "3002") || strings.Contains(body, "figma") {
		t.Fatalf("unexpected report %d %s", res.Code, body)
	}
	reader := csv.NewReader(strings.NewReader(strings.TrimPrefix(body, "\ufeff")))
	reader.Comma = ';'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 8 {
		t.Fatalf("rows %v %v", rows, err)
	}
	if got := strings.Join(rows[1][9:18], ","); got != "1,1,2,1,1,2,1,1,1" {
		t.Fatalf("totals %s\n%s", got, body)
	}
	if rows[1][21] != "100.0" || rows[1][22] != "100.0" {
		t.Fatalf("conversions: %v", rows[1])
	}
	for _, row := range rows {
		if row[4] == "go-hack" && (row[5] != "' =1+1;Test" || strings.Join(row[18:], ",") != "1,3,2,,100.0,33.3,1") {
			t.Fatalf("card %v", row)
		}
	}
	if _, err := pool.Exec(ctx, "DELETE FROM users WHERE telegram_id=3002"); err != nil {
		t.Fatal(err)
	}
}
