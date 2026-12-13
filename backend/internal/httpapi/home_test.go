package httpapi

import (
	"context"
	"encoding/json"
	"github.com/Zusemar/coursesHack/backend/internal/domain"
	"reflect"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	homePath            = "/api/home"
	recommendationsPath = "/api/me/recommendations"
)

func TestHomeRequestValidation(t *testing.T) {
	router := NewRouter(nil, nil, nil, nil, nil, testAuthenticator(testBotToken, ""))
	header := signedIdentity(domain.Identity{ID: 1, FirstName: "Тест"}, time.Now())
	feedback := recommendationsPath + "/meetup/feedback"
	requireAPIError(t, profileRequest(router, "GET", homePath, "", "", "tma invalid"), 401, "AUTH_INVALID")
	requireAPIError(t, profileRequest(router, "GET", homePath+"?userId=1", "", ""), 400, "INVALID_ARGUMENT")
	requireAPIError(t, profileRequest(router, "GET", recommendationsPath, "", ""), 401, "AUTH_REQUIRED")
	requireAPIError(t, profileRequest(router, "POST", feedback, "application/json", `{"action":"undo"}`), 401, "AUTH_REQUIRED")
	requireAPIError(t, profileRequest(router, "POST", feedback, "text/plain", "undo", header), 415, "UNSUPPORTED_MEDIA_TYPE")
	for _, query := range []string{"limit=0", "limit=21", "limit=", "limit=+1", "limit=1&limit=2", "limit=2&userId=1"} {
		requireAPIError(t, profileRequest(router, "GET", recommendationsPath+"?"+query, "", "", header), 400, "INVALID_ARGUMENT")
	}
	for _, body := range []string{`{}`, `{"action":"hide"}`, `{"action":"undo","userId":"1"}`, `{"action":"undo"} {}`} {
		requireAPIError(t, profileRequest(router, "POST", feedback, "application/json", body, header), 400, "INVALID_ARGUMENT")
	}
}

func TestPostgresHome(t *testing.T) {
	cfg := postgresTestConfig(t, "HOME_TEST_DATABASE_URL", "home_test")
	ctx := context.Background()
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if _, err := pool.Exec(ctx, homeFixture); err != nil {
		t.Fatal(err)
	}
	router := newTestRouter(pool, testAuthenticator(testBotToken, ""))
	alice := signedIdentity(domain.Identity{ID: 2001, FirstName: "Алиса"}, time.Now())
	bob := signedIdentity(domain.Identity{ID: 2002, FirstName: "Борис"}, time.Now())

	call := func(method, path, body, header string, want int, result any) {
		t.Helper()
		contentType := ""
		if body != "" {
			contentType = "application/json"
		}
		var headers []string
		if header != "" {
			headers = append(headers, header)
		}
		resp := profileRequest(router, method, path, contentType, body, headers...)
		if resp.Code != want {
			t.Fatalf("%s %s: HTTP %d, want %d: %s", method, path, resp.Code, want, resp.Body)
		}
		if header != "" && resp.Header().Get("Cache-Control") != "private, no-store" {
			t.Fatal("personal response must not be cached")
		}
		if result != nil {
			if err := json.Unmarshal(resp.Body.Bytes(), result); err != nil {
				t.Fatal(err)
			}
		}
	}
	home := func(header string) homeResponse {
		t.Helper()
		var result homeResponse
		call("GET", homePath, "", header, 200, &result)
		return result
	}
	setInterests := func(values string) {
		t.Helper()
		call("PUT", "/api/me/interests", `{"interests":`+values+`}`, alice, 200, nil)
	}
	requireRecommendations := func(recs []recommendationResponse, want ...string) {
		t.Helper()
		if recs == nil || len(recs) != len(want) {
			t.Fatalf("recommendations = %+v, want %v", recs, want)
		}
		for i, rec := range recs {
			if rec.Activity.ID != want[i] || rec.Score <= 0 || len(rec.Reasons) == 0 {
				t.Fatalf("recommendation %d = %+v, want %s", i, rec, want[i])
			}
		}
	}

	t.Run("guest and first visit without a stored profile", func(t *testing.T) {
		guest := home("")
		requireRecommendations(guest.Recommendations)
		if guest.Upcoming != nil || guest.HasPreferences || guest.Featured == nil || guest.Featured.ID != "lesson" {
			t.Fatalf("guest home: %+v", guest)
		}
		newUser := home(alice)
		if newUser.Upcoming != nil || newUser.HasPreferences || newUser.Homework == nil || len(newUser.Homework) != 0 ||
			newUser.Campus != "МИСИС" || !reflect.DeepEqual(guest.NewEvents, newUser.NewEvents) {
			t.Fatalf("first visit: %+v", newUser)
		}
		requireRecommendations(newUser.Recommendations, "go-deadline", "go-meetup", "design", "lesson", "later")
		if len(guest.Highlights) != 1 || guest.Highlight == nil || guest.Highlight.ID != "closed-deadline" ||
			len(guest.NewEvents) != 3 || guest.NewEvents[0].ID != "go-meetup" ||
			len(guest.Services) != 2 || guest.Services[0].URL != nil || guest.Services[0].Route == nil ||
			*guest.Services[0].Route != "#/mentors" || guest.Services[1].Route == nil || *guest.Services[1].Route != "#/catalog/club" {
			t.Fatalf("public blocks: %+v", guest)
		}
	})

	t.Run("interest and skill matches, ranking and feedback", func(t *testing.T) {
		setInterests(`["Go","Backend"]`)
		got := home(alice)
		// The dictionary relates Go and Backend, so a Go-only deadline outranks the meetup.
		requireRecommendations(got.Recommendations, "go-deadline", "go-meetup", "lesson", "later", "design")
		if !got.HasPreferences || got.Recommendations[0].Score != 5.4 ||
			got.Recommendations[0].Reasons[0].Type != "interest" {
			t.Fatalf("ranking: %+v", got.Recommendations)
		}
		var limited []recommendationResponse
		call("GET", recommendationsPath+"?limit=1", "", alice, 200, &limited)
		requireRecommendations(limited, "go-deadline")

		feedback := recommendationsPath + "/go-meetup/feedback"
		for range 2 {
			call("POST", feedback, `{"action":"not_interested"}`, alice, 200, nil)
		}
		requireRecommendations(home(alice).Recommendations, "go-deadline", "lesson", "later", "design")
		if home(alice).NewEvents[0].ID != "go-meetup" {
			t.Fatal("feedback changed the public feed")
		}
		requireRecommendations(home(bob).Recommendations, "go-deadline", "go-meetup", "design", "lesson", "later")
		for range 2 {
			call("POST", feedback, `{"action":"undo"}`, alice, 200, nil)
		}
		requireRecommendations(home(alice).Recommendations, "go-deadline", "go-meetup", "lesson", "later", "design")
		call("POST", recommendationsPath+"/cancelled/feedback", `{"action":"not_interested"}`, alice, 404, nil)
	})

	t.Run("interest changes and no suitable activities", func(t *testing.T) {
		setInterests(`["Дизайн"]`)
		requireRecommendations(home(alice).Recommendations, "design", "go-deadline", "go-meetup", "lesson", "later")
		// The interest dictionary relates Figma to design cards.
		setInterests(`["Figma"]`)
		figma := home(alice).Recommendations
		requireRecommendations(figma, "design", "go-deadline", "go-meetup", "lesson", "later")
		if reason := figma[0].Reasons[0]; reason.Type != "interest" || reason.Text != "Близко к интересу «Figma»" {
			t.Fatalf("dictionary match: %+v", figma[0].Reasons)
		}
		setInterests(`["ML"]`)
		got := home(alice)
		// Without matches the selection falls back to the nearest cards.
		requireRecommendations(got.Recommendations, "go-deadline", "go-meetup", "design", "lesson", "later")
		if !got.HasPreferences || len(got.NewEvents) == 0 {
			t.Fatalf("home with no matches: %+v", got)
		}
		setInterests(`[]`)
		if home(alice).HasPreferences {
			t.Fatal("empty selections still count as preferences")
		}
	})

	t.Run("enrollment and direct registration share calendar next", func(t *testing.T) {
		call("PUT", "/api/activities/go-meetup/saved/me", "", alice, 201, nil)
		if home(alice).Upcoming != nil {
			t.Fatal("a plan was treated as registration")
		}
		call("POST", "/api/courses/backend/enrollment", "", alice, 200, nil)
		call("POST", "/api/activities/go-meetup/registrations", "", alice, 201, nil)
		got := home(alice)
		if got.Upcoming == nil || got.Upcoming.ID != "go-meetup" || !got.Upcoming.Viewer.Saved {
			t.Fatalf("registered home: %+v", got.Upcoming)
		}
		// The Go meetup registration makes other Go cards relevant.
		requireRecommendations(got.Recommendations, "go-deadline", "later", "design")
		if got.Recommendations[0].Reasons[0].Type != "history" {
			t.Fatalf("history reason: %+v", got.Recommendations[0].Reasons)
		}
		day := time.Now().Format(time.DateOnly)
		var calendar calendarResponse
		call("GET", calendarPath+"?from="+day+"&to="+day, "", alice, 200, &calendar)
		if !reflect.DeepEqual(calendar.Next, got.Upcoming) {
			t.Fatalf("home upcoming = %+v, calendar next = %+v", got.Upcoming, calendar.Next)
		}
		if home(bob).Upcoming != nil {
			t.Fatal("other user's registration leaked")
		}
		call("DELETE", "/api/activities/go-meetup/registrations/me", "", alice, 200, nil)
		lesson := home(alice).Upcoming
		if lesson == nil || lesson.ID != "lesson" || lesson.Viewer.Registration.Via != "course" {
			t.Fatalf("next enrolled lesson: %+v", lesson)
		}
		call("DELETE", "/api/courses/backend/enrollment", "", alice, 200, nil)
		if home(alice).Upcoming != nil {
			t.Fatal("cancelled enrollment still appears")
		}
	})

	t.Run("activity withdrawn after publication", func(t *testing.T) {
		if _, err := pool.Exec(ctx, "UPDATE activities SET published_at = NULL WHERE id = $1", "go-meetup"); err != nil {
			t.Fatal(err)
		}
		got := home(alice)
		// The save of the withdrawn meetup still describes the student's taste.
		requireRecommendations(got.Recommendations, "go-deadline", "lesson", "later", "design")
		for _, event := range got.NewEvents {
			if event.ID == "go-meetup" {
				t.Fatal("withdrawn activity still appears in public events")
			}
		}
	})
}

const homeFixture = `
INSERT INTO courses (id, title, about, art, color, published_at, enrollment_open)
VALUES ('backend', 'Backend', '', 'arc', 'mint', now(), true);

INSERT INTO activities (id, kind, title, description, eyebrow, series, poster_number,
                        art, color, organizer, external, source_name, tags, published_at,
                        deadline_at, hidden_in_catalog, registration_enabled)
SELECT id, kind, id, '', '', '', '01', 'arc', 'mint', 'ITAM', external,
       CASE WHEN external THEN 'Партнёр' END, tags, now() + published::interval,
       now() + deadline::interval, hidden, enabled
FROM (VALUES
    ('go-meetup', 'meetup', false, ARRAY['go','backend'], '0 sec', NULL, false, true),
    ('go-deadline', 'internship', true, ARRAY['go'], '0 sec', '2 days', false, false),
    ('design', 'meetup', false, ARRAY['дизайн'], '0 sec', NULL, false, false),
    ('lesson', 'course', false, ARRAY['backend'], '0 sec', NULL, false, false),
    ('later', 'meetup', false, ARRAY['go'], '0 sec', NULL, false, false),
    ('expired', 'meetup', false, ARRAY['go'], '0 sec', NULL, false, false),
    ('closed-deadline', 'hackathon', false, ARRAY['go'], '0 sec', '-1 day', false, false),
    ('cancelled', 'meetup', false, ARRAY['go'], NULL, NULL, false, false),
    ('unpublished', 'meetup', false, ARRAY['go'], '2 days', NULL, false, false),
    ('hidden', 'meetup', false, ARRAY['go'], '0 sec', NULL, true, false),
    ('undated', 'meetup', false, ARRAY['go'], '0 sec', NULL, false, false)
) AS fixture(id, kind, external, tags, published, deadline, hidden, enabled);

UPDATE activities SET course_id = 'backend', lesson_number = 1 WHERE id = 'lesson';

INSERT INTO activity_sessions (id, activity_id, starts_at, ends_at)
SELECT id, id, now() + starts::interval, now() + starts::interval + interval '1 hour'
FROM (VALUES
    ('go-meetup', '1 day'), ('design', '2 days'), ('lesson', '3 days'), ('later', '8 days'),
    ('closed-deadline', '4 days'), ('expired', '-2 days'), ('cancelled', '12 hours'),
    ('unpublished', '12 hours'), ('hidden', '12 hours')
) AS schedule(id, starts);
`
