package httpapi

import (
	"context"
	"errors"
	"fmt"
	"net/http/httptest"
	"regexp"
	"slices"
	"testing"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
	"github.com/Zusemar/coursesHack/backend/internal/repository/postgres"
	"github.com/Zusemar/coursesHack/backend/internal/service"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestPostgresCheckins(t *testing.T) {
	ctx := context.Background()
	pool, err := pgxpool.NewWithConfig(ctx, postgresTestConfig(t, "REGISTRATION_TEST_DATABASE_URL", "checkins"))
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	exec := func(sql string) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	exec(registrationFixture + `
 INSERT INTO activity_sessions(id,activity_id,starts_at,ends_at) VALUES
 ('second','event',now()+interval '3 hours',now()+interval '4 hours'),
 ('outside','external',now(),now()+interval '1 hour');`)
	repo := postgres.NewParticipationRepository(pool)
	catalog := postgres.NewCatalogRepository(pool)
	svc := service.NewCheckins(repo, testBotToken)
	zone, _ := time.LoadLocation("Europe/Moscow")
	router := NewRouter(pool.Ping, service.NewCatalog(catalog), service.NewStudentFeed(catalog), nil, service.NewParticipation(repo), testAuthenticator(testBotToken, ""), WithCheckins(svc), WithStats(service.NewWrapped(catalog, zone)))
	alice := signedIdentity(domain.Identity{ID: 1001, FirstName: "Alice"}, time.Now())
	bob := signedIdentity(domain.Identity{ID: 1002, FirstName: "Bob"}, time.Now())
	request := func(method, path, user string) *httptest.ResponseRecorder {
		return profileRequest(router, method, path, "", "", user)
	}
	const path = "/api/checkins"
	const session = "event-session"
	post := func(user, id, code string) *httptest.ResponseRecorder {
		return profileRequest(router, "POST", path, "application/json", fmt.Sprintf(`{"sessionId":%q,"code":%q}`, id, code), user)
	}
	issue := func(id string) string {
		t.Helper()
		code, expires, err := svc.Issue(ctx, id, 20*time.Minute)
		if err != nil || !regexp.MustCompile(`^[0-9]{6}$`).MatchString(code) || time.Until(expires) < 19*time.Minute {
			t.Fatalf("issue: %v %v", expires, err)
		}
		return code
	}
	requireAPIError(t, profileRequest(router, "POST", path, "", ""), 401, "AUTH_REQUIRED")
	requireAPIError(t, profileRequest(router, "GET", "/api/me/attendances", "", ""), 401, "AUTH_REQUIRED")
	for _, body := range []string{`{"sessionId":"second","code":123456}`, `{"sessionId":"second","code":"123456","userId":1}`, `{"sessionId":"second","code":"1234"}`} {
		requireAPIError(t, profileRequest(router, "POST", path, "application/json", body, alice), 400, "INVALID_ARGUMENT")
	}
	if _, _, err := svc.Issue(ctx, "outside", time.Minute); !errors.Is(err, domain.ErrExternal) {
		t.Fatal(err)
	}
	if _, _, err := svc.Issue(ctx, "missing", time.Minute); !errors.Is(err, domain.ErrResourceNotFound) {
		t.Fatal(err)
	}
	requireAPIError(t, post(bob, "outside", "000000"), 409, "EXTERNAL")
	requireAPIError(t, post(bob, "missing", "000000"), 404, "NOT_FOUND")
	old := issue(session)
	requireJSON[savedActivityResponse](t, request("PUT", "/api/activities/event/saved/me", bob), 201)
	requireAPIError(t, post(bob, session, old), 403, "NOT_REGISTERED")
	requireJSON[registrationResponse](t, request("POST", "/api/activities/event/registrations", alice), 201)
	requireAPIError(t, post(alice, "second", old), 409, "WRONG_CODE")
	expired := issue(session)
	requireAPIError(t, post(alice, session, old), 409, "WRONG_CODE")
	exec("UPDATE checkin_codes SET valid_from=now()-interval '2 hours', expires_at=now()-interval '1 hour' WHERE revoked_at IS NULL")
	requireAPIError(t, post(alice, session, expired), 409, "WRONG_CODE")
	code := issue(session)
	wrong := string('0'+(code[0]-'0'+1)%10) + code[1:]
	requireAPIError(t, post(alice, session, wrong), 409, "WRONG_CODE")
	results := make(chan *httptest.ResponseRecorder, 4)
	for range 4 {
		go func() { results <- post(alice, session, code) }()
	}
	var first attendanceResponse
	for range 4 {
		v := requireJSON[attendanceResponse](t, <-results, 200)
		if v.ID == "" || v.SessionID != session || v.ActivityID != "event" || v.CheckedInAt.IsZero() || first.ID != "" && first != v {
			t.Fatal("inconsistent duplicate")
		}
		first = v
	}
	if first != requireJSON[attendanceResponse](t, post(alice, session, code), 200) {
		t.Fatal("changed on replay")
	}
	card := requireJSON[activityDetailResponse](t, request("GET", "/api/activities/event", alice), 200)
	if card.Viewer.Attendance == nil || card.Viewer.Attendance.SessionID != session || card.Sessions[0].CheckedInAt == nil || card.Sessions[1].CheckedInAt != nil {
		t.Fatal("attendance projection")
	}
	other := requireJSON[activityDetailResponse](t, request("GET", "/api/activities/event", bob), 200)
	if other.Viewer.Attendance != nil || other.Sessions[0].CheckedInAt != nil {
		t.Fatal("cross-user leak")
	}
	day := time.Now().In(zone)
	cal := requireJSON[calendarResponse](t, request("GET", "/api/me/calendar?from="+day.Format(time.DateOnly)+"&to="+day.AddDate(0, 0, 1).Format(time.DateOnly), alice), 200)
	statuses := map[string]string{}
	for _, v := range cal.Items {
		if v.Status != nil {
			statuses[v.ID] = *v.Status
		}
	}
	if cal.Next == nil || cal.Next.Session.ID != "second" {
		t.Fatal("missing next session")
	}
	if statuses[session] != "attended" || statuses["second"] != "registered" {
		t.Fatal(statuses)
	}
	requireJSON[enrollmentResponse](t, request("POST", "/api/courses/course/enrollment", alice), 200)
	requireJSON[attendanceResponse](t, post(alice, "lesson-session", issue("lesson-session")), 200)
	const optionsPath = "/api/me/checkin-options"
	requireAPIError(t, profileRequest(router, "GET", optionsPath, "", ""), 401, "AUTH_REQUIRED")
	exec(`
INSERT INTO activity_sessions(id,activity_id,starts_at,ends_at) VALUES
 ('old','event',now()-interval '16 days',now()-interval '15 days'),
 ('recent','event',now()-interval '15 days',now()-interval '13 days'),
 ('future','event',now()+interval '60 days',now()+interval '61 days');`)
	options := requireJSON[[]checkinOptionResponse](t, request("GET", optionsPath, alice), 200)
	var ids []string
	for _, option := range options {
		ids = append(ids, option.ID)
	}
	slices.Sort(ids)
	if !slices.Equal(ids, []string{"future", "lesson-two-session", "recent", "second"}) {
		t.Fatal(ids)
	}
	if options := requireJSON[[]checkinOptionResponse](t, request("GET", optionsPath, bob), 200); options == nil || len(options) != 0 {
		t.Fatal(options)
	}
	lessonCourse := requireJSON[struct{ Progress struct{ Attended int } }](t, request("GET", "/api/courses/course", alice), 200)
	if lessonCourse.Progress.Attended != 1 {
		t.Fatal("missing course visit")
	}
	requireAPIError(t, post(alice, session, code), 429, "RATE_LIMITED")
	visits := requireJSON[[]visitResponse](t, request("GET", "/api/me/attendances", alice), 200)
	if len(visits) != 2 || visits[1].ID != first.ID {
		t.Fatal(visits)
	}
	stats := requireJSON[statsResponse](t, request("GET", statsPath, alice), 200)
	if stats.Visits != 2 || stats.Courses != 1 || stats.Registrations != 1 {
		t.Fatal(stats)
	}
	rows, err := catalog.Report(ctx, day.Add(-time.Hour), day.Add(time.Hour), false)
	if err != nil || len(rows) == 0 || rows[0][23] /* Посещения */ != "2" {
		t.Fatal(rows, err)
	}
}
