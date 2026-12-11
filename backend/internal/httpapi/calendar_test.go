package httpapi

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/auth"
	"github.com/Zusemar/coursesHack/backend/internal/catalog"
	"github.com/Zusemar/coursesHack/backend/internal/profile"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const calendarPath = "/api/me/calendar"

func TestCalendarRequestValidation(t *testing.T) {
	router := NewRouter(nil, nil, nil, auth.NewVerifier(testBotToken, ""))
	header := signedIdentity(auth.Identity{ID: 1, FirstName: "Тест"}, time.Now())
	valid := calendarPath + "?from=2026-12-01&to=2026-12-31"
	requireAPIError(t, profileRequest(router, "GET", valid, "", ""), 401, "AUTH_REQUIRED")
	requireAPIError(t, profileRequest(router, "GET", valid, "", "", "tma invalid"), 401, "AUTH_INVALID")
	requireAPIError(t, profileRequest(router, "GET", valid, "application/json", "{}", header), 400, "INVALID_ARGUMENT")

	for _, query := range []string{
		"", "from=2026-12-01", "from=2026-12-01&to=", "from=2026-02-30&to=2026-03-01",
		"from=2026-12-1&to=2026-12-01", "from=2026-12-01T00:00:00Z&to=2026-12-01",
		"from=2026-12-02&to=2026-12-01", "from=2026-12-01&to=2027-01-01",
		"from=2026-12-01&to=2026-12-01&to=2026-12-02", "from=2026-12-01&to=%ZZ",
		"from=2026-12-01&to=2026-12-31&userId=2",
	} {
		t.Run(query, func(t *testing.T) {
			requireAPIError(t, profileRequest(router, "GET", calendarPath+"?"+query, "", "", header), 400, "INVALID_ARGUMENT")
		})
	}
	moscow, err := time.LoadLocation("Europe/Moscow")
	if err != nil {
		t.Fatal(err)
	}
	start, end, err := calendarRange("from=2026-12-01&to=2026-12-31", moscow)
	if err != nil || start.UTC().Format(time.RFC3339) != "2026-11-30T21:00:00Z" || end.UTC().Format(time.RFC3339) != "2026-12-31T21:00:00Z" {
		t.Fatalf("31-day window: %v, %v, %v", start, end, err)
	}
}

func TestPostgresCalendar(t *testing.T) {
	cfg := postgresTestConfig(t, "CALENDAR_TEST_DATABASE_URL", "calendar_test")
	ctx := context.Background()
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	router := NewRouter(pool.Ping, catalog.NewStore(pool), profile.NewStore(pool), auth.NewVerifier(testBotToken, ""))
	server := httptest.NewServer(router)
	t.Cleanup(server.Close)

	now := time.Now()
	alice := signedIdentity(auth.Identity{ID: 1001, FirstName: "Алиса"}, now)
	bob := signedIdentity(auth.Identity{ID: 1002, FirstName: "Борис"}, now)
	do := func(method, path, authorization string, status int) []byte {
		t.Helper()
		req, err := http.NewRequest(method, server.URL+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		if authorization != "" {
			req.Header.Set("Authorization", authorization)
		}
		res, err := server.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		body, err := io.ReadAll(res.Body)
		if err != nil || res.StatusCode != status {
			t.Fatalf("%s %s: HTTP %d, %s, %v; expected %d", method, path, res.StatusCode, body, err, status)
		}
		if res.Header.Get("Cache-Control") != "private, no-store" {
			t.Fatal("personal response must not be cached")
		}
		return body
	}

	// Midnight in Moscow, independent of the host and database time zones.
	base := now.UTC().Truncate(24*time.Hour).AddDate(0, 0, 5).Add(21 * time.Hour)
	path := func(offset int) string {
		day := base.AddDate(0, 0, offset).Add(3 * time.Hour).Format(time.DateOnly)
		return calendarPath + "?from=" + day + "&to=" + day
	}
	get := func(offset int, header string) catalog.Calendar {
		t.Helper()
		var result catalog.Calendar
		if err := json.Unmarshal(do("GET", path(offset), header, 200), &result); err != nil {
			t.Fatal(err)
		}
		return result
	}
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	wantItems := func(result catalog.Calendar, want ...string) {
		t.Helper()
		got := make([]string, 0, len(result.Items))
		for _, item := range result.Items {
			got = append(got, item.ID)
		}
		if !slices.Equal(got, want) {
			t.Fatalf("session IDs = %v, want %v", got, want)
		}
	}
	wantStatus := func(item catalog.CalendarItem, want string, saved bool) {
		t.Helper()
		if !item.Mine || item.Status == nil || *item.Status != want || item.Saved != saved {
			t.Fatalf("item = %+v, want personal status %q and saved %t", item, want, saved)
		}
	}

	t.Run("empty calendar and authorization", func(t *testing.T) {
		do("GET", path(0), "", 401)
		got := get(0, alice)
		if got.Items == nil || len(got.Items) != 0 || got.Deadlines == nil || len(got.Deadlines) != 0 || got.Next != nil {
			t.Fatalf("empty calendar: %+v", got)
		}
	})

	exec(calendarFixture, pgx.QueryExecModeSimpleProtocol, base,
		base.Add(2*time.Hour).In(time.FixedZone("UTC-5", -5*60*60)).Format(time.RFC3339))

	const event = "/api/activities/event"
	const enrollment = "/api/courses/course/enrollment"

	t.Run("Moscow range, deadlines, sorting and public layer", func(t *testing.T) {
		got := get(0, bob)
		wantItems(got, "public-a", "public-z", "public-later")
		if len(got.Deadlines) != 2 || got.Deadlines[0].ID != "public-deadline" ||
			!got.Deadlines[0].Date.Equal(base) || got.Deadlines[1].ID != "only-deadline-deadline" ||
			got.Deadlines[1].Href != "#/activity/only-deadline" || got.Deadlines[1].Mine ||
			!got.Deadlines[1].Date.Equal(base.Add(2*time.Hour)) {
			t.Fatalf("day 0 deadlines: %+v", got.Deadlines)
		}
		if got.Items[0].Mine || got.Items[0].Status != nil || got.Next != nil {
			t.Fatalf("new user should only see public events: %+v", got)
		}
		got = get(-1, bob)
		wantItems(got, "ends-at-midnight", "public-a", "public-z")
		if len(got.Deadlines) != 0 {
			t.Fatalf("previous day deadlines: %+v", got.Deadlines)
		}
		got = get(1, bob)
		wantItems(got, "public-a", "public-z", "starts-next-day")
		if len(got.Deadlines) != 1 || got.Deadlines[0].ID != "starts-next-deadline" {
			t.Fatalf("day 1 deadlines: %+v", got.Deadlines)
		}
	})

	t.Run("registration and plan overlap; frontend JSON", func(t *testing.T) {
		do("PUT", event+"/saved/me", alice, 201)
		got := get(0, alice)
		wantItems(got, "public-a", "public-z", "event-session", "public-later")
		wantStatus(got.Items[2], "planned", true)
		if got.Next != nil {
			t.Fatalf("saved-only event must not be next: %+v", got.Next)
		}

		do("POST", event+"/registrations", alice, 201)
		got = get(0, alice)
		wantItems(got, "public-a", "public-z", "event-session", "public-later")
		wantStatus(got.Items[2], "registered", true)
		if got.Next == nil || got.Next.ID != "event" || got.Next.Session == nil || got.Next.Session.ID != "event-session" ||
			got.Next.Viewer.Registration == nil || !got.Next.Viewer.Saved {
			t.Fatalf("registered and saved next: %+v", got.Next)
		}

		var raw struct {
			Items     []map[string]json.RawMessage
			Deadlines []map[string]json.RawMessage
		}
		if err := json.Unmarshal(do("GET", path(0), alice, 200), &raw); err != nil {
			t.Fatal(err)
		}
		for key, want := range map[string]string{
			"activityId": `"event"`, "mine": "true", "saved": "true", "external": "false",
			"status": `"registered"`, "building": `"Б"`, "room": `"308"`, "previousRoom": "null",
			"startsAt": `"` + base.Add(time.Hour).Format(time.RFC3339) + `"`,
		} {
			if value := string(raw.Items[2][key]); value != want {
				t.Errorf("CalendarItem.%s = %s, want %s", key, value, want)
			}
		}
		if string(raw.Deadlines[1]["href"]) != `"#/activity/event"` || string(raw.Deadlines[1]["mine"]) != "true" {
			t.Fatalf("deadline JSON: %s / %s", raw.Deadlines[1]["href"], raw.Deadlines[1]["mine"])
		}
		wantItems(get(0, bob), "public-a", "public-z", "public-later")

		do("DELETE", event+"/saved/me", alice, 200)
		got = get(0, alice)
		wantItems(got, "public-a", "public-z", "event-session", "public-later")
		wantStatus(got.Items[2], "registered", false)
		do("PUT", event+"/saved/me", alice, 201)
		do("DELETE", event+"/registrations/me", alice, 200)
		got = get(0, alice)
		wantItems(got, "public-a", "public-z", "event-session", "public-later")
		wantStatus(got.Items[2], "planned", true)
		if got.Next != nil {
			t.Fatalf("next after canceling registration: %+v", got.Next)
		}
		do("DELETE", event+"/saved/me", alice, 200)
		wantItems(get(0, alice), "public-a", "public-z", "public-later")
	})

	t.Run("enrollment and current schedule", func(t *testing.T) {
		do("POST", enrollment, alice, 200)
		got := get(0, alice)
		wantItems(got, "public-a", "public-z", "lesson-a-session", "lesson-b-session", "public-later")
		wantStatus(got.Items[2], "registered", false)
		if got.Next == nil || got.Next.ID != "lesson-a" || got.Next.Viewer.Registration == nil ||
			got.Next.Viewer.Registration.Via != "course" || got.Next.Viewer.Registration.CourseID != "course" {
			t.Fatalf("next course lesson: %+v", got.Next)
		}
		if got := get(3, alice); got.Next == nil || got.Next.ID != "lesson-a" {
			t.Fatalf("next lesson outside the requested window: %+v", got)
		}
		wantItems(get(0, bob), "public-a", "public-z", "public-later")
		exec(`UPDATE activity_sessions
		       SET starts_at = starts_at + interval '24 hours', ends_at = ends_at + interval '24 hours',
		           building = 'В', previous_room = room, room = '412'
		       WHERE id = 'lesson-a-session'`)
		got = get(0, alice)
		wantItems(got, "public-a", "public-z", "lesson-b-session", "public-later")
		if got.Next == nil || got.Next.ID != "lesson-b" {
			t.Fatalf("next lesson after reschedule: %+v", got.Next)
		}
		got = get(1, alice)
		wantItems(got, "public-a", "public-z", "starts-next-day", "lesson-a-session")
		moved := got.Items[3]
		if moved.Building == nil || *moved.Building != "В" || moved.Room == nil || *moved.Room != "412" ||
			moved.PreviousRoom == nil || *moved.PreviousRoom != "308" || !moved.StartsAt.Equal(base.Add(26*time.Hour)) {
			t.Fatalf("moved lesson: %+v", moved)
		}
		exec("DELETE FROM activity_sessions WHERE id = 'lesson-b-session'")
		wantItems(get(0, alice), "public-a", "public-z", "public-later")
		do("PUT", "/api/activities/lesson-a/saved/me", alice, 201)
		do("DELETE", enrollment, alice, 200)
		got = get(1, alice)
		wantItems(got, "public-a", "public-z", "starts-next-day", "lesson-a-session")
		wantStatus(got.Items[3], "planned", true)
		if got.Next != nil {
			t.Fatalf("next after leaving the course: %+v", got.Next)
		}
		do("DELETE", "/api/activities/lesson-a/saved/me", alice, 200)
		wantItems(get(1, alice), "public-a", "public-z", "starts-next-day")
	})

	t.Run("external plans; internships always excluded", func(t *testing.T) {
		do("PUT", "/api/activities/external/saved/me", alice, 201)
		do("PUT", "/api/activities/internship/saved/me", alice, 201)
		got := get(0, alice)
		wantItems(got, "public-a", "public-z", "external-session", "public-later")
		wantStatus(got.Items[2], "planned", true)
		if !got.Items[2].External || got.Next != nil {
			t.Fatalf("saved external event: %+v", got.Items[2])
		}
		if len(got.Deadlines) != 3 || got.Deadlines[1].ID != "external-deadline" || !got.Deadlines[1].Mine {
			t.Fatalf("external deadline: %+v", got.Deadlines)
		}
		wantItems(get(0, bob), "public-a", "public-z", "public-later")
		exec("UPDATE activities SET published_at = NULL WHERE id = 'external'")
		got = get(0, alice)
		wantItems(got, "public-a", "public-z", "public-later")
		if len(got.Deadlines) != 2 {
			t.Fatalf("unpublished deadline: %+v", got.Deadlines)
		}
	})
}

const calendarFixture = `
INSERT INTO courses (id, title, about, art, color, published_at, enrollment_open)
VALUES ('course', 'Course', '', 'arc', 'mint', now(), true);

INSERT INTO activities (id, title, kind, description, eyebrow, series, poster_number, art, color, organizer,
                        published_at, registration_enabled, external, source_name, hidden_in_catalog,
                        course_id, lesson_number, deadline_at)
SELECT id, id, kind, '', '', '', '01', 'arc', 'mint', 'ITAM', now(), id = 'event', external,
       CASE WHEN external THEN 'Fixture' END, hidden, course_id, lesson_number,
       CASE WHEN id = 'only-deadline' THEN $2::timestamptz ELSE $1::timestamptz + deadline::interval END
FROM (VALUES
    ('event', 'meetup', false, true, NULL, NULL, '30 minutes'),
    ('external', 'hackathon', true, false, NULL, NULL, '1 hour'),
    ('internship', 'internship', true, false, NULL, NULL, '1 hour'),
    ('public', 'meetup', false, false, NULL, NULL, '0 hours'),
    ('starts-next', 'meetup', false, false, NULL, NULL, '24 hours'),
    ('ends-exactly', 'meetup', false, false, NULL, NULL, NULL),
    ('only-deadline', 'hackathon', false, false, NULL, NULL, NULL),
    ('lesson-a', 'course', false, true, 'course', 1, NULL),
    ('lesson-b', 'course', false, true, 'course', 2, NULL)
) AS fixture(id, kind, external, hidden, course_id, lesson_number, deadline);

INSERT INTO activity_sessions (id, activity_id, starts_at, ends_at, building, room)
SELECT id, activity_id, $1::timestamptz + starts::interval, $1::timestamptz + ends::interval, 'Б', '308'
FROM (VALUES
    ('event-session', 'event', '1 hour', '2 hours'),
    ('external-session', 'external', '1 hour', '2 hours'),
    ('internship-session', 'internship', '1 hour', '2 hours'),
    ('public-z', 'public', '-1 hour', '30 hours'),
    ('public-a', 'public', '-1 hour', '30 hours'),
    ('public-later', 'public', '3 hours', '4 hours'),
    ('starts-next-day', 'starts-next', '24 hours', '25 hours'),
    ('ends-at-midnight', 'ends-exactly', '-2 hours', '0 hours'),
    ('lesson-b-session', 'lesson-b', '2 hours', '3 hours'),
    ('lesson-a-session', 'lesson-a', '2 hours', '3 hours')
) AS sessions(id, activity_id, starts, ends);
`
