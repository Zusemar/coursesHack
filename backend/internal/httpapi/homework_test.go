package httpapi

import (
	"context"
	"testing"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
	"github.com/Zusemar/coursesHack/backend/internal/repository/postgres"
	"github.com/Zusemar/coursesHack/backend/internal/service"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestPostgresHomework(t *testing.T) {
	ctx := context.Background()
	pool, err := pgxpool.NewWithConfig(ctx, postgresTestConfig(t, "CATALOG_TEST_DATABASE_URL", "homework_test"))
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if _, err := pool.Exec(ctx, registrationFixture+`
 INSERT INTO homeworks(id,course_id,title,description,deadline_at) VALUES
 ('hw','course','Practice','A',now()+interval '1 day'),
 ('late','course','Late','B',now()-interval '1 day'),
 ('extra','course','Extra','C',NULL);`); err != nil {
		t.Fatal(err)
	}
	repo := postgres.NewCatalogRepository(pool)
	catalog := service.NewCatalog(repo)
	router := NewRouter(pool.Ping, catalog, service.NewStudentFeed(repo), newTestProfile(pool),
		service.NewParticipation(postgres.NewParticipationRepository(pool)), testAuthenticator(testBotToken, ""), WithHomework(catalog))
	alice := signedIdentity(domain.Identity{ID: 1001, FirstName: "Alice"}, time.Now())
	bob := signedIdentity(domain.Identity{ID: 1002, FirstName: "Bob"}, time.Now())
	const path = "/api/homeworks/hw"
	const submit = path + "/submissions"
	const answer = `{"answer":"  Решение  "}`
	const enrollment = "/api/courses/course/enrollment"
	requireAPIError(t, profileRequest(router, "POST", submit, "application/json", answer), 401, "AUTH_REQUIRED")
	requireAPIError(t, profileRequest(router, "POST", submit, "application/json", answer, bob), 403, "NOT_ENROLLED")
	requireAPIError(t, profileRequest(router, "POST", submit, "application/json", `{"answer":" "}`, alice), 400, "INVALID_ARGUMENT")
	requireAPIError(t, profileRequest(router, "POST", submit, "application/json", `{"answer":"a","userId":2}`, alice), 400, "INVALID_ARGUMENT")
	requireAPIError(t, profileRequest(router, "GET", "/api/homeworks/missing", "", ""), 404, "NOT_FOUND")
	requireJSON[enrollmentResponse](t, profileRequest(router, "POST", enrollment, "", "", alice), 200)
	get := func(id, user string) homeworkResponse {
		return requireJSON[homeworkResponse](t, profileRequest(router, "GET", "/api/homeworks/"+id, "", "", user), 200)
	}
	if got := get("late", alice); got.Status != "overdue" || !got.Enrolled {
		t.Fatal(got)
	}
	detail := requireJSON[courseDetailResponse](t, profileRequest(router, "GET", "/api/courses/course", "", "", alice), 200)
	if len(detail.Homeworks) != 3 || detail.Homeworks[2].Deadline != nil {
		t.Fatal(detail.Homeworks)
	}
	check := func(want int) {
		t.Helper()
		mine := requireJSON[[]myCourseResponse](t, profileRequest(router, "GET", "/api/me/courses", "", "", alice), 200)
		home := requireJSON[homeResponse](t, profileRequest(router, "GET", "/api/home", "", "", alice), 200)
		if len(mine) != 1 || mine[0].OpenHomework != want || len(home.Homework) != want {
			t.Fatal(mine, home.Homework)
		}
		today := time.Now().In(time.FixedZone("MSK", 3*3600))
		calendar := requireJSON[calendarResponse](t, profileRequest(router, "GET", "/api/me/calendar?from="+today.Format(time.DateOnly)+"&to="+today.AddDate(0, 0, 3).Format(time.DateOnly), "", "", alice), 200)
		found := false
		for _, d := range calendar.Deadlines {
			if d.Kind == "homework" {
				if d.ActivityID != nil || !d.Mine || d.Href != "#/homework/hw" {
					t.Fatal(d)
				}
				found = true
			}
		}
		if found != (want == 2) {
			t.Fatal(calendar.Deadlines)
		}
	}
	check(2)
	got := requireJSON[homeworkResponse](t, profileRequest(router, "POST", submit, "application/json", answer, alice), 200)
	if got.Status != "submitted" || got.Submission == nil || got.Submission.Answer != "Решение" {
		t.Fatal(got)
	}
	check(1)
	requireJSON[enrollmentResponse](t, profileRequest(router, "POST", enrollment, "", "", bob), 200)
	if get("hw", bob).Submission != nil || requireJSON[homeworkResponse](t, profileRequest(router, "GET", path, "", ""), 200).Submission != nil {
		t.Fatal("answer exposed")
	}
	if _, err := pool.Exec(ctx, `UPDATE homework_submissions SET grade='9/10',feedback='Good'`); err != nil {
		t.Fatal(err)
	}
	if get("hw", alice).Status != "graded" {
		t.Fatal("missing grade")
	}
	requireAPIError(t, profileRequest(router, "POST", submit, "application/json", answer, alice), 409, "GRADED")
	requireJSON[enrollmentResponse](t, profileRequest(router, "DELETE", enrollment, "", "", alice), 200)
	if get("hw", alice).Submission != nil {
		t.Fatal("answer visible after leaving")
	}
	requireAPIError(t, profileRequest(router, "POST", submit, "application/json", answer, alice), 403, "NOT_ENROLLED")
}
