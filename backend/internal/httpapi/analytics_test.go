package httpapi

import (
	"context"
	"encoding/csv"
	"strings"
	"testing"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
	"github.com/Zusemar/coursesHack/backend/internal/repository/postgres"
	"github.com/Zusemar/coursesHack/backend/internal/service"
	"github.com/jackc/pgx/v5/pgxpool"
)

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
	staff := signedIdentity(domain.Identity{ID: 3001, FirstName: "Алиса"}, now)
	student := signedIdentity(domain.Identity{ID: 3002, FirstName: "Борис"}, now)
	repo := postgres.NewCatalogRepository(pool)
	router := NewRouter(nil, nil, nil, nil, nil, testAuthenticator(testBotToken, ""), WithAnalytics(repo))
	for method, path := range map[string]string{"GET": "/api/directorate/analytics/export", "POST": "/api/directorate/analytics/send"} {
		if resp := profileRequest(router, method, path+"?from="+day+"&to="+day, "", "", staff); resp.Code != 404 {
			t.Fatalf("report endpoint %s still exposed: %d", path, resp.Code)
		}
	}
	if resp := profileRequest(router, "GET", "/api/me/analytics-access", "", "", staff); resp.Code != 404 {
		t.Fatal(resp.Code)
	}
	requireAPIError(t, profileRequest(router, "POST", "/api/me/analytics/activity/old/view", "", ""), 401, "AUTH_REQUIRED")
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
	window, err := service.ParseReportWindow(day, day, zone)
	if err != nil {
		t.Fatal(err)
	}
	data, caption, err := window.Export(ctx, repo)
	if err != nil {
		t.Fatal(err)
	}
	body := string(data)
	if !strings.Contains(caption, "Активировались · 1 (100.0%)") || !strings.Contains(caption, "Перешли к организатору · 1") || strings.Contains(caption, "Алиса") {
		t.Fatal(caption)
	}
	demo := window
	demo.Demo = true
	sample, label, err := demo.Export(ctx, repo)
	if err != nil || !strings.HasPrefix(label, "ДЕМО") || !strings.HasPrefix(demo.Filename(), "itam-demo-") || strings.Count(string(sample), "ДЕМО · Синтетические данные") != 24 || strings.Contains(string(sample), "go-hack") {
		t.Fatal("invalid demo report", err)
	}
	if after, err := window.CSV(ctx, repo); err != nil || string(after) != body {
		t.Fatal("real report changed after demo")
	}
	for _, id := range []string{"old", "old", "go-hack"} {
		if r := profileRequest(router, "POST", "/api/me/analytics/activity/"+id+"/save", "", "", student); r.Code != 204 {
			t.Fatal(r.Code)
		}
	}
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM analytics_events WHERE action='save' AND item_id='old' AND user_id=3002").Scan(&count); err != nil || count != 1 {
		t.Fatalf("external saves %d %v", count, err)
	}
	if !strings.HasPrefix(body, "\ufeff") || strings.Contains(body, "Алиса") || strings.Contains(body, "3002") || strings.Contains(body, "figma") {
		t.Fatalf("unexpected report %s", body)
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
		if row[4] == "go-hack" && (row[5] != "' =1+1;Test" || strings.Join(row[18:26], ",") != "1,3,2,,100.0,33.3,1,0") {
			t.Fatalf("card %v", row)
		}
	}
	for _, path := range []string{"app/launch/open", "app/catalog/open", "app/catalog/open", "activity/old/impression", "activity/old/impression"} {
		if resp := profileRequest(router, "POST", "/api/me/analytics/"+path, "", "", student); resp.Code != 204 {
			t.Fatal(resp.Body.String())
		}
	}
	requireAPIError(t, profileRequest(router, "POST", "/api/me/analytics/app/private/open", "", "", student), 400, "INVALID_ARGUMENT")
	if _, err := pool.Exec(ctx, `INSERT INTO analytics_events(user_id,entity,item_id,action,occurred_at)
 SELECT 3002,'app','launch','open',now()-d*interval '1 day' FROM unnest(array[9,8,2]) d
 UNION ALL SELECT 3001,'app','launch','open',now()-interval '10 days'`); err != nil {
		t.Fatal(err)
	}
	w, _ := service.ParseReportWindow(now.AddDate(0, 0, -12).Format(time.DateOnly), day, zone)
	report, err := repo.Report(ctx, w.From, w.Until, false)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(report[0][24:37], ","); got != "1,100.0,100.0,100.0,2,1,1,2,50.0,50.0,Каталог 1,2,2" {
		t.Fatalf("reach %s", got)
	}
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM analytics_events WHERE action='impression' OR item_id='catalog'").Scan(&count); err != nil || count != 2 {
		t.Fatalf("deduplication %d %v", count, err)
	}
	if _, err := pool.Exec(ctx, "DELETE FROM users WHERE telegram_id=3002"); err != nil {
		t.Fatal(err)
	}
}
