package httpapi

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/repository/postgres"
	"github.com/Zusemar/coursesHack/backend/internal/service"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestPostgresExternalImport(t *testing.T) {
	cfg := postgresTestConfig(t, "CATALOG_TEST_DATABASE_URL", "import_test")
	ctx := context.Background()
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	// The duplicate one hour later must still be on the same Moscow day.
	zone, err := time.LoadLocation("Europe/Moscow")
	if err != nil {
		t.Fatal(err)
	}
	date := time.Now().In(zone).AddDate(0, 0, 3)
	day := time.Date(date.Year(), date.Month(), date.Day(), 12, 0, 0, 0, zone)
	if _, err := pool.Exec(ctx, `
		INSERT INTO activities (id, kind, title, description, eyebrow, series, poster_number, art, color, organizer, published_at)
		VALUES ('winter', 'hackathon', 'Зимний Хакатон', '', '', '', '01', 'arc', 'mint', 'ITAM', now())
	`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO activity_sessions (id, activity_id, starts_at, ends_at) VALUES ('winter-1', 'winter', $1, $1::timestamptz + interval '1 hour')
	`, day); err != nil {
		t.Fatal(err)
	}
	router := newTestRouter(pool, testAuthenticator(testBotToken, ""))
	importer := service.NewExternalImporter(postgres.NewExternalImportRepository(pool))
	at := func(d time.Time) *time.Time { return &d }
	events := []service.RawEvent{
		{ExternalID: "a", Title: "Тестовый митап", URL: "https://example.org/a", Organizer: "Example", Location: "Онлайн",
			StartsAt: at(day.Add(2 * time.Hour)), EndsAt: at(day.Add(4 * time.Hour)), Tags: []string{"Go"}},
		{ExternalID: "b", Title: "зимний  хакатон", URL: "https://example.org/b", StartsAt: at(day.Add(time.Hour))},
		{ExternalID: "c", Title: "Без ссылки", StartsAt: at(day)},
	}
	run := func(publish bool) map[string]service.ImportResult {
		t.Helper()
		results, err := importer.Import(ctx, events, service.ImportOptions{Source: "Example Feed", DefaultKind: "meetup", Publish: publish, Now: time.Now()})
		if err != nil {
			t.Fatal(err)
		}
		byID := map[string]service.ImportResult{}
		for _, r := range results {
			byID[r.ExternalID] = r
		}
		return byID
	}
	detail := func(id string) (int, activityDetailResponse) {
		t.Helper()
		resp := profileRequest(router, "GET", "/api/activities/"+id, "", "")
		var body activityDetailResponse
		if resp.Code == 200 {
			if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
		}
		return resp.Code, body
	}

	first := run(false)
	if first["a"].Outcome != service.ImportCreated || first["b"].Outcome != service.ImportDuplicate || first["c"].Outcome != service.ImportRejected {
		t.Fatalf("first import: %+v", first)
	}
	id := first["a"].ActivityID
	if code, _ := detail(id); code != 404 {
		t.Fatalf("unreviewed import must stay unpublished, got HTTP %d", code)
	}

	second := run(true)
	if second["a"].Outcome != service.ImportUnchanged || second["a"].ActivityID != id {
		t.Fatalf("repeat import: %+v", second["a"])
	}
	code, card := detail(id)
	if code != 200 || !card.External || card.Origin.Scope != "external" || card.Origin.Name != "Example" ||
		card.SourceName == nil || *card.SourceName != "Example Feed" || card.ExternalURL == nil || *card.ExternalURL != "https://example.org/a" ||
		card.RegistrationState != "external" || len(card.Sessions) != 1 || card.Sessions[0].Building == nil || *card.Sessions[0].Building != "Онлайн" {
		t.Fatalf("published card: HTTP %d %+v", code, card)
	}

	events[0].StartsAt, events[0].EndsAt = at(day.Add(26*time.Hour)), at(day.Add(27*time.Hour))
	if third := run(false); third["a"].Outcome != service.ImportUpdated {
		t.Fatalf("changed source must update: %+v", third["a"])
	}
	if _, card := detail(id); len(card.Sessions) != 1 || !card.Sessions[0].StartsAt.Equal(day.Add(26*time.Hour)) {
		t.Fatalf("session after update: %+v", card.Sessions)
	}
	var imports int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM external_imports").Scan(&imports); err != nil || imports != 1 {
		t.Fatalf("external_imports rows: %d, %v", imports, err)
	}
}
