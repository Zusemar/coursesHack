package sources

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

func testConfCal(t *testing.T, handler http.HandlerFunc) *ConfCal {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	moscow, err := time.LoadLocation("Europe/Moscow")
	if err != nil {
		t.Fatal(err)
	}
	source := NewConfCal(moscow)
	source.endpoint = server.URL
	source.http.interval = 0
	return source
}

func fixture(t *testing.T) confCalEvent {
	t.Helper()
	data, err := os.ReadFile("testdata/confcal-page.json")
	if err != nil {
		t.Fatal(err)
	}
	var page confCalPage
	if err := json.Unmarshal(data, &page); err != nil {
		t.Fatal(err)
	}
	return page.Items[0]
}

func sendPage(w http.ResponseWriter, total int, items ...confCalEvent) {
	if items == nil {
		items = []confCalEvent{}
	}
	count := len(items)
	_ = json.NewEncoder(w).Encode(confCalPage{Items: items, Count: &count, Total: &total})
}

func testWindow() (time.Time, time.Time) {
	from := time.Date(2026, 12, 12, 21, 0, 0, 0, time.UTC)
	return from, from.AddDate(0, 0, 30)
}

func TestConfCalPaginationAndConversion(t *testing.T) {
	row := fixture(t)
	other := row
	other.ID++
	other.Title = "Backend webinar"
	other.URL = "https://example.org/backend"
	other.StartsAt = "2026-12-15T17:00:00Z"
	other.Format, other.City, other.Venue = "online", confCalLabel{}, ""
	mirror := other
	mirror.ID++
	mirror.Title = "Another title for the same webinar"
	mirror.URL += "?utm_source=aggregator"
	var gotQueries []string
	source := testConfCal(t, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("date_from") != "2026-12-13" || q.Get("date_to") != "2027-01-11" || q.Get("limit") != "100" {
			t.Errorf("unexpected window or page size: %v", q)
		}
		key := q.Get("city") + q.Get("format") + ":" + q.Get("offset")
		gotQueries = append(gotQueries, key)
		switch key {
		case "moscow:0":
			sendPage(w, 2, row)
		case "moscow:1":
			sendPage(w, 2, other)
		case "online:0":
			sendPage(w, 2, other, mirror)
		case "hybrid:0":
			sendPage(w, 1, row)
		default:
			t.Error(key)
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	from, to := testWindow()
	batch, err := source.Fetch(context.Background(), from, to)
	if err != nil {
		t.Fatal(err)
	}
	if len(batch.Events) != 2 || !reflect.DeepEqual(gotQueries, []string{"moscow:0", "moscow:1", "online:0", "hybrid:0"}) {
		t.Fatalf("batch=%+v queries=%v", batch, gotQueries)
	}
	a, b := batch.Events[0], batch.Events[1]
	if a.ExternalID != "1730" || a.Kind != "meetup" || a.EndsAt != nil || a.Deadline != nil ||
		a.Organizer != "" || a.Topic == "" || a.StartsAt.UTC().Format(time.RFC3339) != "2026-12-13T05:00:00Z" ||
		b.Location != "Онлайн" || batch.Skipped["duplicate_id"] != 2 || batch.Skipped["duplicate_event"] != 1 {
		t.Fatalf("mapping: %+v", batch)
	}
}

func TestConfCalFiltering(t *testing.T) {
	row := fixture(t)
	source := testConfCal(t, nil)
	from, to := testWindow()
	for _, tc := range []struct {
		name, reason string
		change       func(*confCalEvent)
	}{
		{"cancelled", "unsupported_lifecycle", func(r *confCalEvent) { r.Lifecycle = "cancelled" }},
		{"school", "closed_or_ineligible", func(r *confCalEvent) { r.Title = "Олимпиада только для школьников" }},
		{"closed", "closed_or_ineligible", func(r *confCalEvent) { r.Description = "Регистрация закрыта." }},
		{"outside Russia", "closed_or_ineligible", func(r *confCalEvent) { r.Description = "Участие из России недоступно." }},
		{"location", "outside_geography", func(r *confCalEvent) { r.Format, r.City.Slug = "offline", "spb" }},
		{"topics", "outside_topics", func(r *confCalEvent) { r.Topics, r.Tags = nil, nil }},
		{"weak AI label", "outside_topics", func(r *confCalEvent) {
			r.Title, r.Topics, r.Tags = "Форум преподавателей", []confCalLabel{{Slug: "ai"}}, nil
		}},
		{"application period", "registration_window_only", func(r *confCalEvent) { r.Title = "Tech Contest. Приём заявок" }},
		{"date only", "missing_exact_start", func(r *confCalEvent) { r.StartsAt = "2026-12-13" }},
		{"all day", "missing_exact_start", func(r *confCalEvent) { r.AllDay = true }},
		{"missing time", "missing_exact_start", func(r *confCalEvent) { r.StartsAt = "" }},
		{"past", "outside_window", func(r *confCalEvent) { r.StartsAt = from.Add(-time.Nanosecond).Format(time.RFC3339Nano) }},
		{"exclusive end", "outside_window", func(r *confCalEvent) { r.StartsAt = to.Format(time.RFC3339) }},
		{"mirror", "unverified_url", func(r *confCalEvent) { r.URL = "https://confcal.rpa.icu/event/1730" }},
		{"no link", "invalid_import_fields", func(r *confCalEvent) { r.URL = "" }},
		{"no title", "invalid_import_fields", func(r *confCalEvent) { r.Title = "" }},
		{"no id", "missing_id", func(r *confCalEvent) { r.ID = 0 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := row
			tc.change(&r)
			if _, reason := source.candidate(r, from, to); reason != tc.reason {
				t.Fatalf("got %q, want %q", reason, tc.reason)
			}
		})
	}
	row.Title = "CTF для студентов"
	event, reason := source.candidate(row, from, to)
	if reason != "" || event.Kind != "hackathon" || !slices.Contains(event.Tags, "ctf") {
		t.Fatalf("CTF classification: %+v %q", event, reason)
	}
}

func TestConfCalInvalidAndEmpty(t *testing.T) {
	from, to := testWindow()
	for _, tc := range []struct{ body, message string }{
		{`<html>not JSON</html>`, "invalid JSON"},
		{`{"items":[],"count":0}`, "inconsistent pagination"},
		{`{"items":[],"count":0,"total":1}`, "made no progress"},
		{`{"items":[],"count":0,"total":0}`, ""},
	} {
		t.Run(tc.message, func(t *testing.T) {
			source := testConfCal(t, func(w http.ResponseWriter, _ *http.Request) {
				_, _ = fmt.Fprint(w, tc.body)
			})
			batch, err := source.Fetch(context.Background(), from, to)
			if tc.message == "" {
				if err != nil || batch.Events == nil || len(batch.Events) != 0 {
					t.Fatalf("valid empty response: %+v %v", batch, err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.message) || len(batch.Events) != 0 {
				t.Fatalf("failed response: %+v %v", batch, err)
			}
		})
	}
}
