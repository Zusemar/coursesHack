package sources

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestFutureToday(t *testing.T) {
	const card = `{"uuid":"id","publication_type":{"alias":"internship"},"title":"Т-Старт","company":{"alias":"t-bank","caption":"Т-Банк"},"event_status":"published","generatedLink":"/internship/t-bank/t-start?utm_medium=catalog"}`
	const page = `<a type="internship" href="/internship/t-bank/t-start?utm_medium=catalog"><time dateTime="2027-01-01 00:00:00">Приём заявок до: 31 декабря</time></a><script id="__NEXT_DATA__" type="application/json">{"props":{"pageProps":{"data":{"publications":[[],[%s]]}}}}</script>`
	now := time.Date(2026, 12, 31, 20, 0, 0, 0, time.UTC)
	closed := strings.NewReplacer("published", "preregistration", `"id"`, `"wait"`).Replace(card)
	body := fmt.Sprintf(page, strings.Join([]string{card, card, closed, strings.Replace(card, "t-bank", "other", 1)}, ","))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/broken":
			fmt.Fprint(w, "no data")
		case "/conflict":
			fmt.Fprint(w, strings.Replace(body, "31 декабря", "30 декабря", 1))
		case "/denied":
			w.WriteHeader(http.StatusForbidden)
		default:
			fmt.Fprint(w, body)
		}
	}))
	defer server.Close()
	s := NewFutureToday()
	s.http.interval = 0
	s.endpoint = server.URL
	b, err := s.Fetch(t.Context(), now, time.Time{})
	if err != nil || len(b.Internships) != 1 || b.Skipped["duplicate"] != 1 || b.Inactive["wait"] != "preregistration" || b.Skipped["outside_companies"] != 1 {
		t.Fatal(b, err)
	}
	j := b.Internships[0]
	if j.ExternalID != "id" || j.Kind != "internship" || j.DeadlineOn != "2026-12-31" || j.Deadline != nil || j.URL != futureOrigin+"/internship/t-bank/t-start" {
		t.Fatal(j)
	}
	b, err = s.Fetch(t.Context(), now.Add(24*time.Hour), time.Time{})
	if err != nil || len(b.Internships) != 0 || b.Inactive["id"] != "past_deadline" {
		t.Fatal(b, err)
	}
	for _, suffix := range []string{"/broken", "/conflict", "/denied"} {
		s.endpoint = server.URL + suffix
		if _, err = s.Fetch(t.Context(), now, time.Time{}); err == nil {
			t.Fatal(suffix)
		}
	}
}
