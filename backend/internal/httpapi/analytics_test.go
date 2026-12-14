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

type testReportSender struct {
	id      int64
	file    string
	caption string
	data    []byte
	err     error
}

func (s *testReportSender) SendDocument(_ context.Context, id int64, file string, data []byte, caption string) error {
	s.caption = caption
	s.id, s.file, s.data = id, file, data
	return s.err
}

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
	sender := &testReportSender{}
	router := NewRouter(nil, nil, nil, nil, nil, testAuthenticator(testBotToken, ""), WithAnalytics(postgres.NewCatalogRepository(pool), zone, map[int64]bool{3001: true}, sender))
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
	sendPath := strings.Replace(path, "/export?", "/send?", 1)
	requireAPIError(t, profileRequest(router, "POST", sendPath, "", ""), 401, "AUTH_REQUIRED")
	requireAPIError(t, profileRequest(router, "POST", sendPath, "", "", student), 403, "FORBIDDEN")
	requireAPIError(t, profileRequest(router, "POST", sendPath+"&chat_id=3002", "", "", staff), 400, "INVALID_ARGUMENT")
	if sender.id != 0 {
		t.Fatal("unauthorized delivery")
	}
	sent := profileRequest(router, "POST", sendPath, "", "", staff)
	if !strings.Contains(sender.caption, "Активировались · 1 (100.0%)") || !strings.Contains(sender.caption, "Перешли к организатору · 1") || strings.Contains(sender.caption, "Алиса") {
		t.Fatal(sender.caption)
	}
	if sent.Code != 200 || sender.id != 3001 || string(sender.data) != body || sender.file != "itam-"+day+"-"+day+".csv" {
		t.Fatal("invalid report delivery", sent.Code)
	}
	for _, id := range []string{"old", "old", "go-hack"} {
		if r := profileRequest(router, "POST", "/api/me/analytics/activity/"+id+"/save", "", "", student); r.Code != 204 {
			t.Fatal(r.Code)
		}
	}
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM analytics_events WHERE action='save' AND item_id='old' AND user_id=3002").Scan(&count); err != nil || count != 1 {
		t.Fatalf("external saves %d %v", count, err)
	}
	sender.err = service.ErrRecipientUnavailable
	requireAPIError(t, profileRequest(router, "POST", sendPath, "", "", staff), 409, "CHAT_UNAVAILABLE")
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
	repo := postgres.NewCatalogRepository(pool)
	w, _ := service.ParseReportWindow(now.AddDate(0, 0, -12).Format(time.DateOnly), day, zone)
	report, err := repo.Report(ctx, w.From, w.Until)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(report[0][24:], ","); got != "1,100.0,100.0,100.0,2,1,1,2,50.0,50.0,Каталог 1,2,2" {
		t.Fatalf("reach %s", got)
	}
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM analytics_events WHERE action='impression' OR item_id='catalog'").Scan(&count); err != nil || count != 2 {
		t.Fatalf("deduplication %d %v", count, err)
	}
	if _, err := pool.Exec(ctx, "DELETE FROM users WHERE telegram_id=3002"); err != nil {
		t.Fatal(err)
	}
}
