package sources

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"
)

func TestSobesFetch(t *testing.T) {
	list, err := os.ReadFile("testdata/sobes-list.html")
	if err != nil {
		t.Fatal(err)
	}
	detail, err := os.ReadFile("testdata/sobes-detail.html")
	if err != nil {
		t.Fatal(err)
	}
	closedID := "aaaaaaaa-0000-0000-0000-000000000003"
	foreignID := "aaaaaaaa-0000-0000-0000-000000000004"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/vacancies":
			if got := r.URL.Query().Get("grades"); got != "intern" {
				t.Errorf("grades = %q", got)
			}
			if r.URL.Query().Get("page") == "" {
				fmt.Fprint(w, string(list))
				return
			}
			if r.URL.Query().Get("after") != "opaque" {
				t.Error("pagination did not follow published cursor")
			}
			fmt.Fprintf(w, `<main id="main">
				<h2><a href="/vacancies/aaaaaaaa-0000-0000-0000-000000000001-duplicate">same ID</a></h2>
				<h2><a href="/vacancies/%s-closed">Go Developer</a></h2>
				<div class="var(--row-sub"><span>Стажёр</span></div>
				<h2><a href="/vacancies/%s-foreign">Go Developer</a></h2>
				<div class="var(--row-sub"><span>Стажёр</span></div>
			</main>`, closedID, foreignID)
		case strings.Contains(r.URL.Path, closedID):
			fmt.Fprint(w, strings.Replace(string(detail), "<dl>", "<dl><dt>Статус</dt><dd>Закрыта</dd>", 1))
		case strings.Contains(r.URL.Path, foreignID):
			fmt.Fprint(w, strings.NewReplacer("Москва, Россия", "Toronto, Canada", `"RU"`, `"CA"`).Replace(string(detail)))
		case strings.HasSuffix(r.URL.Path, "-go-developer"):
			fmt.Fprint(w, string(detail))
		default:
			t.Errorf("unexpected request %s", r.URL)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	var progress bytes.Buffer
	s := NewSobes(2, false, &progress)
	s.endpoint = server.URL + "/vacancies"
	s.http.interval = 0
	now := time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC)
	batch, err := s.Fetch(context.Background(), now, now)
	if err != nil {
		t.Fatal(err)
	}
	if log := progress.String(); !strings.Contains(log, "загружаю страницу 1") ||
		!strings.Contains(log, "страница 2: карточек в списке") {
		t.Errorf("missing collection progress: %s", log)
	}
	if len(batch.Internships) != 1 || batch.Limited {
		t.Fatalf("batch = %#v", batch)
	}
	if batch.Inactive[closedID] != "closed" {
		t.Fatal(batch.Inactive)
	}
	for _, reason := range []string{"duplicate_id", "experienced_grade", "closed", "outside_or_unconfirmed_geography"} {
		if batch.Skipped[reason] != 1 {
			t.Errorf("reason %s = %d", reason, batch.Skipped[reason])
		}
	}
	job := batch.Internships[0]
	if job.Organizer != "Компания" || job.EmployerURL == "" || job.Source != "sobestech" ||
		job.Topic != "Backend" || job.Salary != "30 000 ₽" || job.PublishedAt == nil || job.UpdatedAt == nil ||
		job.StartsAt != nil || job.Deadline != nil || job.Status != "listed_unverified" || len(job.Tags) != 2 {
		t.Fatalf("job = %#v", job)
	}
}

func TestSobesGradeSelection(t *testing.T) {
	strict := NewSobes(1, false, nil)
	if strict.gradeRejection("Junior", "Go Developer") != "no_eligible_grade" ||
		strict.gradeRejection("Стажёр / Junior", "Python Developer") != "" ||
		strict.gradeRejection("Стажёр", "Senior Go Developer") != "experienced_grade" ||
		strict.gradeRejection("", "Стажёр-разработчик") != "no_eligible_grade" {
		t.Fatal("strict grade filter")
	}
	if NewSobes(1, true, nil).gradeRejection("Junior", "Go Developer") != "" {
		t.Fatal("Junior is unavailable when enabled")
	}
}

func TestSobesReadsStreamedDetailAndKeepsCalendarDate(t *testing.T) {
	detail, err := os.ReadFile("testdata/sobes-detail.html")
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		response := strings.NewReplacer(
			`"dateModified"`, `"validThrough":"2027-01-20","jobStartDate":"2027-02-01","dateModified"`,
			`<main id="main">`, `<main id="main"><template id="B:1"></template></main><div hidden id="S:1">`,
			"</main>\n", "</div>\n",
		)
		// Serve the shells as distinct elements, followed by the deferred payload.
		body := strings.TrimSuffix(string(detail), "</main>\n")
		fmt.Fprint(w, response.Replace(body), "</div>")
	}))
	defer server.Close()
	s := NewSobes(1, false, nil)
	address, err := url.Parse(server.URL + "/vacancies/aaaaaaaa-0000-0000-0000-000000000001-go-developer")
	if err != nil {
		t.Fatal(err)
	}
	card := sobesCard{id: "aaaaaaaa-0000-0000-0000-000000000001", url: address}
	now := time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC)
	job, reason, err := s.details(context.Background(), card, now)
	if err != nil || reason != "" || job.StartsAt != nil || job.Deadline != nil ||
		job.StartsOn != "2027-02-01" || job.DeadlineOn != "2027-01-20" {
		t.Fatalf("job=%#v reason=%q err=%v", job, reason, err)
	}
}

func TestSobesMissingVersusGone(t *testing.T) {
	for code, want := range map[int]string{404: "not_found", 410: "removed"} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(code) }))
		address, _ := url.Parse(server.URL)
		_, reason, err := NewSobes(1, false, nil).details(t.Context(), sobesCard{url: address}, time.Now())
		server.Close()
		if err != nil || reason != want {
			t.Fatalf("%d: %s, %v", code, reason, err)
		}
	}
}
