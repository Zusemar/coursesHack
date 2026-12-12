package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/auth"
	"github.com/Zusemar/coursesHack/backend/internal/catalog"
	"github.com/Zusemar/coursesHack/backend/internal/service"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestParticipationUnavailableResponse(t *testing.T) {
	res := httptest.NewRecorder()
	writeActivityActionError(res, service.ErrParticipationUnavailable)
	requireAPIError(t, res, http.StatusServiceUnavailable, "UNAVAILABLE")
	const want = "{\"code\":\"UNAVAILABLE\",\"message\":\"Личные действия временно недоступны\"}\n"
	if res.Body.String() != want {
		t.Fatalf("got %q, want %q", res.Body.String(), want)
	}
}

func TestActivityActionsRequestValidation(t *testing.T) {
	router := NewRouter(nil, nil, nil, nil, auth.NewVerifier(testBotToken, ""))
	header := signedIdentity(auth.Identity{ID: 1, FirstName: "Тест"}, time.Now())
	for _, route := range []struct{ method, path string }{
		{"POST", "/api/activities/activity/registrations"},
		{"DELETE", "/api/activities/activity/registrations/me"},
		{"PUT", "/api/activities/activity/saved/me"},
		{"DELETE", "/api/activities/activity/saved/me"},
		{"POST", "/api/courses/course/enrollment"},
		{"DELETE", "/api/courses/course/enrollment"},
		{"GET", "/api/me/courses"},
	} {
		t.Run(route.method+" "+route.path, func(t *testing.T) {
			requireAPIError(t, profileRequest(router, route.method, route.path, "", ""), 401, "AUTH_REQUIRED")
			requireAPIError(t, profileRequest(router, route.method, route.path, "", "", "tma invalid"), 401, "AUTH_INVALID")
			requireAPIError(t, profileRequest(router, route.method, route.path+"?userId=2", "", "", header), 400, "INVALID_ARGUMENT")
			requireAPIError(t, profileRequest(router, route.method, route.path, "application/json", `{"userId":2}`, header), 400, "INVALID_ARGUMENT")
		})
	}
	requireAPIError(t, profileRequest(router, "POST", "/api/activities/Bad_id/registrations", "", "", header), 400, "INVALID_ARGUMENT")
}

func requireJSON[T any](t *testing.T, res *httptest.ResponseRecorder, status int) T {
	t.Helper()
	var body T
	if res.Code != status || json.Unmarshal(res.Body.Bytes(), &body) != nil {
		t.Fatalf("got %d %s, expected HTTP %d with JSON", res.Code, res.Body.String(), status)
	}
	return body
}

func TestPostgresActivityActions(t *testing.T) {
	cfg := postgresTestConfig(t, "REGISTRATION_TEST_DATABASE_URL", "registration_test")
	ctx := context.Background()
	openPool := func() *pgxpool.Pool {
		t.Helper()
		pool, err := pgxpool.NewWithConfig(ctx, cfg)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(pool.Close)
		return pool
	}
	pool := openPool()
	verifier := auth.NewVerifier(testBotToken, "")
	router := newTestRouter(pool, verifier)
	if _, err := pool.Exec(ctx, registrationFixture); err != nil {
		t.Fatal(err)
	}

	now := time.Now()
	alice := signedIdentity(auth.Identity{ID: 1001, FirstName: "Алиса"}, now)
	bob := signedIdentity(auth.Identity{ID: 1002, FirstName: "Борис"}, now)
	do := func(method, path string, header ...string) *httptest.ResponseRecorder {
		return profileRequest(router, method, path, "", "", header...)
	}
	const activity = "/api/activities/event"
	const registration = activity + "/registrations"
	const plan = activity + "/saved/me"
	const enrollment = "/api/courses/course/enrollment"
	const myCourses = "/api/me/courses"

	type viewer struct {
		Registration   *catalog.Registration
		Saved, Planned bool
	}
	type activityCard struct {
		ID, RegistrationState string
		SeatsLeft             *int
		Viewer                viewer
	}
	getActivity := func(path string, header ...string) activityCard {
		t.Helper()
		return requireJSON[activityCard](t, do("GET", path, header...), 200)
	}
	wantViewer := func(got viewer, registrationID string, saved bool) {
		t.Helper()
		id := ""
		if got.Registration != nil {
			id = got.Registration.ID
		}
		if id != registrationID || got.Saved != saved || got.Planned != saved {
			t.Fatalf("viewer = %+v, registration ID %q, expected %q and saved %t", got, id, registrationID, saved)
		}
	}
	wantOK := func(res *httptest.ResponseRecorder) {
		t.Helper()
		if !requireJSON[struct{ OK bool }](t, res, 200).OK {
			t.Fatal("expected ok response")
		}
	}

	t.Run("unavailable cards", func(t *testing.T) {
		for _, tc := range []struct {
			id, code string
			status   int
		}{
			{"missing", "NOT_FOUND", 404},
			{"unpublished", "NOT_FOUND", 404},
			{"closed", "REGISTRATION_CLOSED", 409},
			{"started", "REGISTRATION_CLOSED", 409},
			{"no-date", "REGISTRATION_CLOSED", 409},
			{"disabled", "REGISTRATION_DISABLED", 409},
			{"lesson", "REGISTRATION_DISABLED", 409},
			{"external", "EXTERNAL", 409},
		} {
			requireAPIError(t, do("POST", "/api/activities/"+tc.id+"/registrations", alice), tc.status, tc.code)
		}
		requireAPIError(t, do("DELETE", "/api/activities/missing/registrations/me", alice), 404, "NOT_FOUND")
		requireAPIError(t, do("PUT", "/api/activities/unpublished/saved/me", alice), 404, "NOT_FOUND")
		requireAPIError(t, do("DELETE", "/api/activities/missing/saved/me", alice), 404, "NOT_FOUND")
		requireAPIError(t, do("POST", "/api/courses/closed-course/enrollment", alice), 409, "CLOSED")
		requireAPIError(t, do("DELETE", "/api/courses/missing/enrollment", alice), 404, "NOT_FOUND")
	})

	t.Run("direct registration and independent plans", func(t *testing.T) {
		before := getActivity(activity)
		if before.RegistrationState != "open" || before.SeatsLeft == nil || *before.SeatsLeft != 1 {
			t.Fatalf("open card: %+v", before)
		}
		saved := requireJSON[savedActivityResponse](t, do("PUT", plan, alice), 201)
		if repeat := requireJSON[savedActivityResponse](t, do("PUT", plan, alice), 200); repeat != saved || saved.ActivityID != "event" || saved.SavedAt.IsZero() {
			t.Fatalf("saved plan and replay: %+v, %+v", saved, repeat)
		}
		wantViewer(getActivity(activity, alice).Viewer, "", true)
		response := do("POST", registration, alice)
		reg := requireJSON[registrationResponse](t, response, 201)
		fields := requireJSON[map[string]json.RawMessage](t, response, 201)
		if len(fields) != 4 || fields["id"] == nil || fields["activityId"] == nil || fields["status"] == nil || fields["createdAt"] == nil {
			t.Fatalf("direct registration wire fields: %s", response.Body)
		}
		if reg.ID == "" || reg.Status != "confirmed" || reg.ActivityID != "event" || reg.CreatedAt.IsZero() {
			t.Fatalf("registration: %+v", reg)
		}
		if repeat := requireJSON[registrationResponse](t, do("POST", registration, alice), 200); repeat != reg {
			t.Fatalf("different registration on retry: %+v and %+v", reg, repeat)
		}
		requireAPIError(t, do("POST", registration, bob), 409, "REGISTRATION_FULL")
		current := getActivity(activity, alice)
		if current.RegistrationState != "full" || current.SeatsLeft == nil || *current.SeatsLeft != 0 {
			t.Fatalf("full card: %+v", current)
		}
		wantViewer(current.Viewer, reg.ID, true)
		wantViewer(getActivity(activity, bob).Viewer, "", false)
		wantViewer(getActivity(activity).Viewer, "", false)
		if cache := do("GET", activity, alice).Header().Get("Cache-Control"); cache != "private, no-store" {
			t.Fatalf("personalized cache policy: %q", cache)
		}

		listing := requireJSON[struct {
			Sections []struct{ Items []activityCard }
		}](t, do("GET", "/api/catalog?category=meetup&q=event", alice), 200)
		if len(listing.Sections) != 1 || len(listing.Sections[0].Items) != 1 || listing.Sections[0].Items[0].ID != "event" {
			t.Fatalf("catalog result: %+v", listing)
		}
		wantViewer(listing.Sections[0].Items[0].Viewer, reg.ID, true)
		club := requireJSON[struct{ NextEvent *activityCard }](t, do("GET", "/api/clubs/club", alice), 200)
		if club.NextEvent == nil || club.NextEvent.ID != "event" {
			t.Fatalf("club next event: %+v", club.NextEvent)
		}
		wantViewer(club.NextEvent.Viewer, reg.ID, true)
		similar := requireJSON[[]activityCard](t, do("GET", "/api/activities/disabled/similar", alice), 200)
		if len(similar) != 1 || similar[0].ID != "event" {
			t.Fatalf("similar items: %+v", similar)
		}
		wantViewer(similar[0].Viewer, reg.ID, true)

		wantOK(do("DELETE", registration+"/me", bob))
		wantOK(do("DELETE", plan, bob))
		wantViewer(getActivity(activity, alice).Viewer, reg.ID, true)
		wantOK(do("DELETE", registration+"/me", alice))
		wantOK(do("DELETE", registration+"/me", alice))
		wantViewer(getActivity(activity, alice).Viewer, "", true)
		next := requireJSON[registrationResponse](t, do("POST", registration, alice), 201)
		if next.ID == reg.ID {
			t.Fatal("rebooking should issue a new registration ID")
		}
		if _, err := pool.Exec(ctx, "UPDATE activities SET deadline_at = now() WHERE id = 'event'"); err != nil {
			t.Fatal(err)
		}
		if repeat := requireJSON[registrationResponse](t, do("POST", registration, alice), 200); repeat != next {
			t.Fatalf("retry after deadline: %+v", repeat)
		}
		wantOK(do("DELETE", plan, alice))
		wantOK(do("DELETE", plan, alice))
		wantViewer(getActivity(activity, alice).Viewer, next.ID, false)
		wantOK(do("DELETE", registration+"/me", alice))
		requireAPIError(t, do("POST", registration, bob), 409, "REGISTRATION_CLOSED")

		externalPlan := "/api/activities/external/saved/me"
		requireJSON[savedActivityResponse](t, do("PUT", externalPlan, alice), 201)
		wantViewer(getActivity("/api/activities/external", alice).Viewer, "", true)
	})

	t.Run("course enrollment and reopened backend", func(t *testing.T) {
		for range 2 {
			body := requireJSON[enrollmentResponse](t, do("POST", enrollment, alice), 200)
			if body.CourseID != "course" || !body.Enrolled {
				t.Fatalf("enrollment: %+v", body)
			}
		}
		lesson := getActivity("/api/activities/lesson", alice)
		reg := lesson.Viewer.Registration
		if lesson.RegistrationState != "disabled" || reg == nil || reg.Via != "course" || reg.CourseID != "course" ||
			reg.ActivityID != "lesson" || reg.ID == "" || reg.CreatedAt.IsZero() {
			t.Fatalf("enrollment projection: %+v", lesson)
		}
		second := getActivity("/api/activities/lesson-two", alice).Viewer.Registration
		if second == nil || second.ID != reg.ID || second.ActivityID != "lesson-two" {
			t.Fatalf("second lesson enrollment: %+v", second)
		}
		detail := requireJSON[catalog.CourseDetail](t, do("GET", "/api/courses/course", alice), 200)
		if !detail.Enrolled || !detail.EnrollmentOpen || detail.NextLesson == nil || detail.NextLesson.ID != "lesson" ||
			len(detail.Lessons) != 2 || detail.Lessons[1].Viewer.Registration == nil {
			t.Fatalf("course detail: %+v", detail)
		}
		other := requireJSON[catalog.CourseDetail](t, do("GET", "/api/courses/course", bob), 200)
		if other.Enrolled || other.NextLesson == nil || other.NextLesson.Viewer.Registration != nil {
			t.Fatalf("course detail for another user: %+v", other)
		}
		if courses := requireJSON[[]myCourseResponse](t, do("GET", myCourses, bob), 200); courses == nil || len(courses) != 0 {
			t.Fatalf("expected empty courses for Bob: %+v", courses)
		}
		if _, err := pool.Exec(ctx, "UPDATE courses SET enrollment_open = false WHERE id = 'course'"); err != nil {
			t.Fatal(err)
		}
		requireJSON[map[string]any](t, do("POST", enrollment, alice), 200)
		requireAPIError(t, do("POST", enrollment, bob), 409, "CLOSED")

		persisted := requireJSON[registrationResponse](t, do("POST", "/api/activities/persist/registrations", alice), 201)
		pool.Close()
		pool = openPool()
		router = newTestRouter(pool, verifier)
		wantViewer(getActivity("/api/activities/persist", alice).Viewer, persisted.ID, false)
		wantViewer(getActivity("/api/activities/external", alice).Viewer, "", true)

		courses := requireJSON[[]myCourseResponse](t, do("GET", myCourses, alice), 200)
		if len(courses) != 1 || courses[0].ID != "course" || !courses[0].Enrolled || courses[0].EnrollmentOpen ||
			courses[0].NextLesson == nil || courses[0].Progress.Total != 2 || courses[0].Progress.Done != 1 {
			t.Fatalf("persisted courses: %+v", courses)
		}
		if projected := courses[0].NextLesson.Viewer.Registration; projected == nil || projected.ID != reg.ID {
			t.Fatalf("next lesson registration: %+v", projected)
		}
		for range 2 {
			body := requireJSON[struct{ Enrolled *bool }](t, do("DELETE", enrollment, alice), 200)
			if body.Enrolled == nil || *body.Enrolled {
				t.Fatalf("leave course: %+v", body)
			}
		}
		wantViewer(getActivity("/api/activities/lesson", alice).Viewer, "", false)
		if courses := requireJSON[[]myCourseResponse](t, do("GET", myCourses, alice), 200); courses == nil || len(courses) != 0 {
			t.Fatalf("courses after leaving: %+v", courses)
		}
	})

	t.Run("concurrent last seat", func(t *testing.T) {
		const racePath = "/api/activities/race/registrations"
		results := make(chan *httptest.ResponseRecorder, 2)
		start := make(chan struct{})
		for _, header := range []string{alice, bob} {
			go func() {
				<-start
				results <- do("POST", racePath, header)
			}()
		}
		close(start)
		first, second := <-results, <-results
		if second.Code == 201 {
			first, second = second, first
		}
		requireJSON[registrationResponse](t, first, 201)
		requireAPIError(t, second, 409, "REGISTRATION_FULL")
		var count int
		if err := pool.QueryRow(ctx, "SELECT count(*) FROM registrations WHERE activity_id = 'race'").Scan(&count); err != nil || count != 1 {
			t.Fatalf("expected one registration, got %d, %v", count, err)
		}
	})
}

const registrationFixture = `
INSERT INTO courses (id, title, about, art, color, published_at, enrollment_open)
VALUES ('course', 'Course', '', 'arc', 'mint', now(), true),
       ('closed-course', 'Closed course', '', 'arc', 'mint', now(), false);
INSERT INTO clubs (id, title, summary, about, eyebrow, art, color, published_at)
VALUES ('club', 'Club', '', '', '', 'arc', 'mint', now());
INSERT INTO activities (id, title, kind, club_id, description, eyebrow, series, poster_number,
                        art, color, organizer, published_at, registration_enabled, capacity,
                        deadline_at, external, source_name, course_id, lesson_number, tags)
SELECT id, id, kind, club_id, '', '', '', '01', 'arc', 'mint', 'ITAM',
       now() + published::interval, enabled, capacity, now() + deadline::interval,
       external, CASE WHEN external THEN 'Demo' END, course_id, lesson_number, tags
FROM (VALUES
    ('event', 'meetup', 'club', '0 sec', true, 1, '1 day', false, NULL, NULL, ARRAY['match']),
    ('race', 'meetup', NULL, '0 sec', true, 1, NULL, false, NULL, NULL, '{}'),
    ('persist', 'meetup', NULL, '0 sec', true, NULL, NULL, false, NULL, NULL, '{}'),
    ('closed', 'meetup', NULL, '0 sec', true, NULL, '-1 day', false, NULL, NULL, '{}'),
    ('started', 'meetup', NULL, '0 sec', true, NULL, NULL, false, NULL, NULL, '{}'),
    ('no-date', 'meetup', NULL, '0 sec', true, NULL, NULL, false, NULL, NULL, '{}'),
    ('disabled', 'meetup', NULL, '0 sec', false, NULL, NULL, false, NULL, NULL, ARRAY['match']),
    ('unpublished', 'meetup', NULL, '1 day', true, NULL, NULL, false, NULL, NULL, '{}'),
    ('external', 'meetup', NULL, '0 sec', false, NULL, NULL, true, NULL, NULL, '{}'),
    ('lesson', 'course', NULL, '0 sec', true, NULL, NULL, false, 'course', 2, '{}'),
    ('lesson-two', 'course', NULL, '0 sec', false, NULL, NULL, false, 'course', 1, '{}')
) AS fixture(id, kind, club_id, published, enabled, capacity, deadline, external, course_id, lesson_number, tags);

INSERT INTO activity_sessions (id, activity_id, starts_at, ends_at)
SELECT id || '-session', id, now() + starts::interval, now() + ends::interval
FROM (VALUES ('event', '1 hour', '2 hours'), ('race', '1 hour', '2 hours'),
             ('persist', '1 hour', '2 hours'), ('closed', '1 hour', '2 hours'),
             ('started', '-1 hour', '2 hours'), ('lesson', '1 hour', '2 hours'),
             ('lesson-two', '-2 hours', '-1 hour')) AS sessions(id, starts, ends);
`
