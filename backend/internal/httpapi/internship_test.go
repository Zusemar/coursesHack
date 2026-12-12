package httpapi

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
	"github.com/Zusemar/coursesHack/backend/internal/importer"
	"github.com/Zusemar/coursesHack/backend/internal/repository/postgres"
	"github.com/Zusemar/coursesHack/backend/internal/service"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestPostgresInternshipLifecycle(t *testing.T) {
	cfg := postgresTestConfig(t, "CATALOG_TEST_DATABASE_URL", "lifecycle_test")
	ctx := t.Context()
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	repo := postgres.NewExternalImportRepository(pool)
	router := newTestRouter(pool, testAuthenticator(testBotToken, ""))
	now := time.Now().UTC().Truncate(time.Second)
	at := func(h int) string { return now.Add(time.Duration(h) * time.Hour).Format(time.RFC3339) }
	run := func(body string, publish bool, reopen string, want service.ImportOutcome) string {
		t.Helper()
		rows, err := importer.ParseJSON(strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		result, err := service.NewExternalImporter(repo).Import(ctx, rows, service.ImportOptions{Source: "jobs", DefaultKind: "meetup", Publish: publish, Now: now, ReopenID: reopen})
		if err != nil || len(result) != 1 || result[0].Outcome != want {
			t.Fatalf("%+v %v", result, err)
		}
		return result[0].ActivityID
	}
	feed := func(id, stamp, fields string) string {
		return fmt.Sprintf(`{"events":[{"id":"%s","kind":"internship","title":"Go","url":"https://example.org/jobs"}],"lifecycle":{"source":"jobs","observations":{"%s":{"lastSeenAt":"%s",%s}}}}`, id, id, stamp, fields)
	}
	active := feed("a", at(-4), `"expiresAt":"`+at(1)+`"`)
	id := run(active, false, "", service.ImportCreated)
	get := func(id string, want int) {
		t.Helper()
		r := profileRequest(router, "GET", "/api/activities/"+id, "", "")
		if strings.Contains(r.Body.String(), "expiresAt") {
			t.Fatal("technical expiry leaked into API")
		}
		if r.Code != want {
			t.Fatalf("%s: %d, want %d: %s", id, r.Code, want, r.Body.String())
		}
	}
	get(id, 404)
	run(active, true, "", service.ImportUnchanged)
	get(id, 200)
	run(strings.Replace(active, "Go", "Python", 1), false, "", service.ImportUpdated)
	alice := signedIdentity(domain.Identity{ID: 101, FirstName: "Alice"}, now)
	requireJSON[savedActivityResponse](t, profileRequest(router, "PUT", "/api/activities/"+id+"/saved/me", "", "", alice), 201)
	// A partial file containing only b must leave a alone.
	day := now.AddDate(0, 0, 4).Format(time.DateOnly)
	start := now.AddDate(0, 0, 7).Format(time.DateOnly)
	b := feed("b", at(-3), `"deadlineOn":"`+day+`","startsOn":"`+start+`"`)
	second := run(b, true, "", service.ImportCreated)
	detail := requireJSON[activityDetailResponse](t, profileRequest(router, "GET", "/api/activities/"+second, "", ""), 200)
	if detail.DeadlineOn == nil || *detail.DeadlineOn != day || detail.StartsOn == nil || *detail.StartsOn != start || detail.Deadline != nil || detail.Session != nil {
		t.Fatalf("calendar dates changed precision: %+v", detail)
	}
	if _, err := importer.ParseJSON(strings.NewReader(b[:len(b)-3])); err == nil {
		t.Fatal("accepted partial JSON")
	}
	listing := requireJSON[struct{ Counts map[string]int }](t, profileRequest(router, "GET", "/api/catalog?category=internship&scope=external", "", ""), 200)
	if listing.Counts["internship"] != 2 {
		t.Fatal(listing)
	}
	closeFeed := `{"events":[],"lifecycle":{"source":"jobs","observations":{"a":{"lastSeenAt":"` + at(-2) + `","reason":"closed"}}}}`
	run(closeFeed, false, "", service.ImportWithdrawn)
	get(id, 404)
	get(second, 200)
	run(active, true, "", service.ImportRejected)
	newer := feed("a", at(-1), `"deadlineOn":"`+day+`"`)
	run(newer, true, "", service.ImportRejected)
	get(id, 404)
	run(newer, true, "a", service.ImportUpdated)
	run(closeFeed, false, "", service.ImportRejected)
	get(id, 200)
	var count int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM saved_activities WHERE activity_id=$1 AND user_id=101", id).Scan(&count); err != nil || count != 1 {
		t.Fatal(count, err)
	}
	third := run(feed("c", at(-4), `"expiresAt":"`+at(1)+`"`), true, "", service.ImportCreated)
	run(feed("c", at(-1), `"expiresAt":"`+at(100)+`"`), true, "", service.ImportUnchanged)
	expire := func(stamp time.Time, want int64) {
		t.Helper()
		if n, err := repo.ExpireInternships(ctx, stamp); n != want || err != nil {
			t.Fatal(n, err)
		}
	}
	expire(now.Add(time.Hour), 1)
	get(third, 404)
	expire(now.Add(time.Hour), 0)
	zone, _ := time.LoadLocation("Europe/Moscow")
	midnight, err := time.ParseInLocation(time.DateOnly, day, zone)
	if err != nil {
		t.Fatal(err)
	}
	expire(midnight.AddDate(0, 0, 1).Add(-time.Second), 0)
	expire(midnight.AddDate(0, 0, 1), 2)
	get(id, 404)
	get(second, 404)
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM saved_activities WHERE activity_id=$1", id).Scan(&count); err != nil || count != 1 {
		t.Fatal(count, err)
	}
}
