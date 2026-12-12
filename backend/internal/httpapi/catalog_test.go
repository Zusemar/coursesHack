package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/auth"
	"github.com/Zusemar/coursesHack/backend/internal/catalog"
)

type catalogStub struct {
	myCoursesReader
	calendarReader
	homeStore
	list     func(string, string, string) (catalog.Listing, error)
	activity func(string) (catalog.ActivityDetail, error)
	course   func(string) (catalog.CourseDetail, error)
	club     func(string) (catalog.ClubDetail, error)
	similar  func(string, int) ([]catalog.Activity, error)
}

func (s catalogStub) List(_ context.Context, q, category, scope string) (catalog.Listing, error) {
	return s.list(q, category, scope)
}

func (s catalogStub) Activity(_ context.Context, id string) (catalog.ActivityDetail, error) {
	return s.activity(id)
}

func (s catalogStub) Course(_ context.Context, id string) (catalog.CourseDetail, error) {
	return s.course(id)
}

func (s catalogStub) Club(_ context.Context, id string) (catalog.ClubDetail, error) {
	return s.club(id)
}

func (s catalogStub) Similar(_ context.Context, id string, limit int) ([]catalog.Activity, error) {
	return s.similar(id, limit)
}

func TestCatalogHTTP(t *testing.T) {
	search := "ВЁРСТКА Figma"
	start := time.Date(2026, 12, 12, 16, 0, 0, 0, time.UTC)
	router := NewRouter(nil, catalogStub{
		list: func(q, category, scope string) (catalog.Listing, error) {
			if q != search || category != "course" || scope != "misis" {
				t.Fatalf("unexpected filters %q, %q, %q", q, category, scope)
			}
			return catalog.Listing{
				Categories: []catalog.Category{{ID: "course", Title: "Курсы", Short: "Курсы"}},
				Counts:     map[string]int{"course": 1},
				Sections: []catalog.Section{{
					ID: "course", Title: "Курсы",
					Items: []catalog.CourseSummary{{CourseRef: catalog.CourseRef{ID: "demo-course", Title: "Демо-курс"}}},
				}},
			}, nil
		},
		activity: func(id string) (catalog.ActivityDetail, error) {
			if id != "course" {
				t.Fatalf("unexpected ID %q", id)
			}
			return catalog.ActivityDetail{
				Activity: catalog.Activity{
					ID: id, Type: "course", Kind: "course", Number: "01", Tags: []string{},
					IsDemo: true, RegistrationState: "disabled", Deadline: &start,
				},
				Sessions: []catalog.Session{},
			}, nil
		},
		course: func(id string) (catalog.CourseDetail, error) {
			return catalog.CourseDetail{
				CourseSummary: catalog.CourseSummary{CourseRef: catalog.CourseRef{ID: id}},
				Lessons:       []catalog.Activity{}, PastLessons: []catalog.PastLesson{}, Homeworks: []struct{}{},
			}, nil
		},
		club: func(id string) (catalog.ClubDetail, error) {
			if id != "test-club" {
				t.Fatalf("unexpected club ID %q", id)
			}
			session := &catalog.Session{ID: "event-1", StartsAt: start, EndsAt: start.Add(time.Hour)}
			return catalog.ClubDetail{
				Club:      catalog.Club{ID: id, Tags: []string{}},
				NextEvent: &catalog.Activity{ID: "event", Session: session, Tags: []string{}},
			}, nil
		},
		similar: func(id string, limit int) ([]catalog.Activity, error) {
			want := map[string]int{"course": 3, "custom": 12}
			if limit != want[id] {
				t.Fatalf("unexpected similar args %q, %d", id, limit)
			}
			return []catalog.Activity{}, nil
		},
	}, nil, nil, auth.Verifier{})

	assertJSON := func(path string, want map[string]any) {
		t.Helper()
		res := httptest.NewRecorder()
		router.ServeHTTP(res, httptest.NewRequest(http.MethodGet, path, nil))
		var got map[string]any
		if err := json.Unmarshal(res.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if res.Code != http.StatusOK || res.Header().Get("Content-Type") != "application/json" ||
			res.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("HTTP response: %d %v", res.Code, res.Header())
		}
		for key, value := range want {
			if actual, ok := got[key]; !ok || !reflect.DeepEqual(actual, value) {
				t.Errorf("%s: %s = %#v, want %#v", path, key, actual, value)
			}
		}
	}

	assertJSON("/api/catalog?category=course&scope=misis&q="+url.QueryEscape(search), map[string]any{
		"teamFinder": nil, "wins": nil, "counts": map[string]any{"course": float64(1)},
		"sections": []any{map[string]any{"id": "course", "title": "Курсы", "items": []any{map[string]any{
			"id": "demo-course", "title": "Демо-курс", "nextLesson": nil, "topic": nil, "level": nil,
			"isDemo": false, "art": "", "color": "", "enrolled": false, "enrollmentOpen": false,
		}}}},
	})
	assertJSON("/api/activities/course?user_id=123", map[string]any{
		"id": "course", "number": "01", "session": nil, "sessions": []any{}, "tags": []any{},
		"externalUrl": nil, "sourceName": nil, "clubId": nil, "teamFinder": nil, "seatsLeft": nil,
		"registrationState": "disabled", "isDemo": true, "deadline": "2026-12-12T16:00:00Z",
		"viewer": map[string]any{"registration": nil, "saved": false, "planned": false},
	})
	assertJSON("/api/courses/demo-course", map[string]any{
		"id": "demo-course", "lessons": []any{}, "nextLesson": nil, "platformUrl": nil,
		"enrolled": false, "enrollmentOpen": false,
		"pastLessons": []any{}, "homeworks": []any{},
		"progress": map[string]any{"done": float64(0), "total": float64(0), "attended": nil},
	})
	assertJSON("/api/clubs/test-club", map[string]any{"id": "test-club", "chatUrl": nil})
	for _, path := range []string{"/api/activities/course/similar", "/api/activities/custom/similar?limit=12"} {
		res := httptest.NewRecorder()
		router.ServeHTTP(res, httptest.NewRequest(http.MethodGet, path, nil))
		if res.Code != http.StatusOK || res.Body.String() != "[]\n" {
			t.Fatalf("%s: %d %q", path, res.Code, res.Body.String())
		}
	}
}

func TestCatalogHTTPErrors(t *testing.T) {
	router := NewRouter(nil, catalogStub{
		list: func(_, _, _ string) (catalog.Listing, error) {
			return catalog.Listing{}, catalog.ErrUnavailable
		},
		activity: func(id string) (catalog.ActivityDetail, error) {
			if id == "broken" {
				return catalog.ActivityDetail{}, errors.New("private PostgreSQL error")
			}
			return catalog.ActivityDetail{}, catalog.ErrNotFound
		},
		course:  func(string) (catalog.CourseDetail, error) { return catalog.CourseDetail{}, catalog.ErrNotFound },
		club:    func(string) (catalog.ClubDetail, error) { return catalog.ClubDetail{}, catalog.ErrNotFound },
		similar: func(string, int) ([]catalog.Activity, error) { return nil, catalog.ErrNotFound },
	}, nil, nil, auth.Verifier{})
	for _, tc := range []struct {
		path, header string
		status       int
		code         string
	}{
		{"/api/catalog?category=unknown", "", 400, "INVALID_ARGUMENT"},
		{"/api/catalog?scope=all", "", 400, "INVALID_ARGUMENT"},
		{"/api/catalog?scope=misis&scope=external", "", 400, "INVALID_ARGUMENT"},
		{"/api/courses/bad--slug", "", 400, "INVALID_ARGUMENT"},
		{"/api/courses/missing", "", 404, "NOT_FOUND"},
		{"/api/courses/demo", "tma invalid", 401, "AUTH_INVALID"},
		{"/api/catalog?q=" + url.QueryEscape(strings.Repeat("я", 121)), "", 400, "INVALID_ARGUMENT"},
		{"/api/catalog?q=%FF", "", 400, "INVALID_ARGUMENT"},
		{"/api/catalog?q=%zz", "", 400, "INVALID_ARGUMENT"},
		{"/api/activities/invalid--slug", "", 400, "INVALID_ARGUMENT"},
		{"/api/activities/" + strings.Repeat("a", 101), "", 400, "INVALID_ARGUMENT"},
		{"/api/clubs/Invalid", "", 400, "INVALID_ARGUMENT"},
		{"/api/activities/missing/similar?limit=0", "", 400, "INVALID_ARGUMENT"},
		{"/api/activities/missing/similar?limit=13", "", 400, "INVALID_ARGUMENT"},
		{"/api/activities/missing/similar?limit=2.5", "", 400, "INVALID_ARGUMENT"},
		{"/api/activities/missing/similar?limit=", "", 400, "INVALID_ARGUMENT"},
		{"/api/activities/missing/similar?limit=1&limit=2", "", 400, "INVALID_ARGUMENT"},
		{"/api/catalog", "tma user_id=123", 401, "AUTH_INVALID"},
		{"/api/activities/missing", "", 404, "NOT_FOUND"},
		{"/api/activities/missing/similar", "", 404, "NOT_FOUND"},
		{"/api/clubs/missing", "", 404, "NOT_FOUND"},
		{"/api/catalog", "", 503, "UNAVAILABLE"},
		{"/api/activities/broken", "", 500, "INTERNAL"},
	} {
		t.Run(tc.code+" "+tc.path, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			if tc.header != "" {
				req.Header.Set("Authorization", tc.header)
			}
			res := httptest.NewRecorder()
			router.ServeHTTP(res, req)
			var got map[string]string
			if err := json.Unmarshal(res.Body.Bytes(), &got); err != nil || res.Code != tc.status ||
				len(got) != 2 || got["code"] != tc.code || got["message"] == "" ||
				strings.Contains(res.Body.String(), "private PostgreSQL error") {
				t.Fatalf("got %d %q (%v), want %d %s", res.Code, res.Body.String(), err, tc.status, tc.code)
			}
		})
	}
}

func TestViewerPlanAlias(t *testing.T) {
	for _, saved := range []bool{false, true} {
		raw, err := json.Marshal(catalog.Viewer{Saved: saved})
		if err != nil {
			t.Fatal(err)
		}
		var fields map[string]any
		if err := json.Unmarshal(raw, &fields); err != nil {
			t.Fatal(err)
		}
		if fields["saved"] != saved || fields["planned"] != saved {
			t.Fatalf("saved and planned differ: %s", raw)
		}
	}
}
