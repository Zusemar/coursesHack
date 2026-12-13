package sources

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestHackrusFetch(t *testing.T) {
	fixture, err := os.ReadFile("testdata/hackrus-card.html")
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case hackrusMap + ".xml":
			fmt.Fprint(w, `<sitemapindex xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
				<sitemap><loc>/sitemap-feed-617755803461-part1.xml</loc><lastmod>2026-10-01T10:00:00Z</lastmod></sitemap>
				<sitemap><loc>/sitemap-feed-617755803461-part2.xml</loc><lastmod>2027-01-15T10:00:00Z</lastmod></sitemap>
				<sitemap><loc>https://unrelated.example/sitemap-feed-617755803461-part3.xml</loc><lastmod>2027-01-16T10:00:00Z</lastmod></sitemap>
				</sitemapindex>`)
		case hackrusMap + "-part2.xml":
			fmt.Fprint(w, `<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
				<url><loc>/tpost/a123456789-algorithms</loc><lastmod>2027-01-03T10:00:00Z</lastmod></url>
				<url><loc>/tpost/a123456789-moved</loc></url>
				<url><loc>/tpost/b123456789-other-listing</loc></url>
				<url><loc>/tpost/c123456789-removed</loc></url>
				</urlset>`)
		case "/tpost/a123456789-algorithms", "/tpost/b123456789-other-listing":
			fmt.Fprint(w, string(fixture))
		case "/tpost/c123456789-removed":
			http.NotFound(w, r)
		default:
			t.Errorf("unexpected request %q", r.URL)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	s := NewHackrus(testHackrusMoscow(t))
	s.endpoint = server.URL + hackrusMap + ".xml"
	s.http.interval = 0

	from := time.Date(2027, 1, 15, 0, 0, 0, 0, time.UTC)
	batch, err := s.Fetch(context.Background(), from, from.AddDate(0, 0, 30))
	if err != nil {
		t.Fatal(err)
	}
	if len(batch.Events) != 1 || !batch.Limited || batch.Skipped["duplicate_id"] != 1 ||
		batch.Skipped["duplicate_event"] != 1 || batch.Skipped["removed"] != 1 {
		t.Fatalf("batch = %#v", batch)
	}
	event := batch.Events[0]
	if event.ExternalID != "a123456789" || event.Kind != "hackathon" || event.Location != "Онлайн" ||
		event.Title != "Онлайн-хакатон «Задачи»" || event.Description == "" ||
		event.URL != "https://example.org/hackathon?utm_source=calendar" || event.Deadline != nil ||
		event.StartsAt == nil || event.StartsAt.Format(time.RFC3339) != "2027-01-19T18:00:00+03:00" ||
		event.EndsAt == nil || event.EndsAt.Format(time.RFC3339) != "2027-01-19T20:00:00+03:00" {
		t.Fatalf("event = %#v", event)
	}
}

func TestHackrusCandidateFiltersAndDates(t *testing.T) {
	fixture, err := os.ReadFile("testdata/hackrus-card.html")
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name, old, updated, want string
	}{
		{"missing clock", "19 января, 18:00–20:00 МСК", "19 января", ""},
		{"unknown zone", "19 января, 18:00–20:00 МСК", "19 января, 18:00", ""},
		{"range", "19 января, 18:00–20:00 МСК", "19—22 января", ""},
		{"expired day", "Регистрация до 18 января", "Регистрация до 10 января", "past_deadline"},
		{"past event", "19 января, 18:00–20:00 МСК", "10 января, 18:00–20:00 МСК", "past_event"},
		{"expired deadline", "Регистрация до 18 января", "Регистрация до 10 января в 09:00 МСК", "past_deadline"},
		{"region restriction", "участвовать можно из любой страны.", "только для жителей области.", "restricted_audience"},
		{"closed", "участвовать можно из любой страны.", "регистрация закрыта.", "closed_or_ineligible"},
		{"future deadline", "Когда:</strong> 19 января, 18:00–20:00 МСК.", "Регистрация до</strong> 18 января (12:00) МСК.", ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			s := NewHackrus(testHackrusMoscow(t))
			from := time.Date(2027, 1, 15, 0, 0, 0, 0, time.UTC)
			event, reason := s.candidate([]byte(strings.Replace(string(fixture), test.old, test.updated, 1)),
				"a123456789", "https://example.org/tpost/a123456789", from, from.AddDate(0, 0, 30))
			if test.name == "missing clock" || test.name == "unknown zone" || test.name == "range" {
				if event.StartsAt != nil || event.StartsOn != "2027-01-19" || event.DeadlineOn != "2027-01-18" {
					t.Fatalf("unexpected day precision: %#v", event)
				}
			}
			if reason != test.want {
				t.Fatalf("reason = %q, want %q", reason, test.want)
			}
			if test.name == "future deadline" && (event.StartsAt != nil || event.Deadline == nil || event.Deadline.Hour() != 12) {
				t.Fatalf("deadline-only event = %#v", event)
			}
		})
	}
}

func testHackrusMoscow(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("Europe/Moscow")
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

func TestHackrusAudience(t *testing.T) {
	for _, tc := range []struct{ text, place string }{
		{"Школьники 8–11-х классов", ""},
		{"Приглашаем школьников с 1 по 6 класс. Нужен взрослый наставник", ""},
		{"Школьники 7–8 классов и студенты", "Место уточняется"},
		{"Школьники и студенты\nФормат: офлайн, Воронеж", "офлайн, Воронеж"},
	} {
		place, _, ok := hackrusLocation(tc.text)
		if ok != (tc.place != "") || place != tc.place {
			t.Errorf("%s: %q, eligible %v", tc.text, place, ok)
		}
	}
}

func TestHackrusCacheVersion(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, r.URL.Path) }))
	defer server.Close()
	s := NewHackrus(testHackrusMoscow(t))
	s.CacheDir = t.TempDir()
	s.http.interval = 0
	for i, version := range []string{"01", "01", "02"} {
		want := []string{"/0", "/0", "/2"}[i]
		got, err := s.card(context.Background(), "a123456789", "2026-12-"+version+"T12:00:00Z", fmt.Sprintf("%s/%d", server.URL, i))
		if err != nil || string(got) != want {
			t.Fatalf("got %q, %v; want %q", got, err, want)
		}
	}
}
