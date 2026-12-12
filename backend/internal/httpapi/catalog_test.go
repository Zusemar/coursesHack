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
	"github.com/Zusemar/coursesHack/backend/internal/domain"
	"github.com/Zusemar/coursesHack/backend/internal/service"
)

type catalogStub struct {
	myCoursesReader
	list     func(string, string, string) (service.Listing, error)
	activity func(string) (service.ActivityDetail, error)
	course   func(string) (service.CourseDetail, error)
	club     func(string) (service.ClubDetail, error)
	similar  func(string, int) ([]service.Activity, error)
}

func (s catalogStub) List(_ context.Context, _ int64, q, category, scope string) (service.Listing, error) {
	return s.list(q, category, scope)
}

func (s catalogStub) Activity(_ context.Context, _ int64, id string) (service.ActivityDetail, error) {
	return s.activity(id)
}

func (s catalogStub) Course(_ context.Context, _ int64, id string) (service.CourseDetail, error) {
	return s.course(id)
}

func (s catalogStub) Club(_ context.Context, _ int64, id string) (service.ClubDetail, error) {
	return s.club(id)
}

func (s catalogStub) Similar(_ context.Context, _ int64, id string, limit int) ([]service.Activity, error) {
	return s.similar(id, limit)
}

func TestCatalogHTTP(t *testing.T) {
	search := "ВЁРСТКА Figma"
	start := time.Date(2026, 12, 12, 16, 0, 0, 0, time.UTC)
	router := NewRouter(nil, catalogStub{
		list: func(q, category, scope string) (service.Listing, error) {
			if q != search || category != "course" || scope != "misis" {
				t.Fatalf("unexpected filters %q, %q, %q", q, category, scope)
			}
			return service.Listing{
				Categories: []service.Category{{ID: "course", Title: "Курсы", Short: "Курсы"}},
				Counts:     map[string]int{"course": 1},
				Sections: []service.Section{{
					ID: "course", Title: "Курсы",
					Courses: []service.CourseSummary{{Course: domain.Course{CourseRef: domain.CourseRef{ID: "demo-course", Title: "Демо-курс"}}}},
				}},
			}, nil
		},
		activity: func(id string) (service.ActivityDetail, error) {
			if id != "course" {
				t.Fatalf("unexpected ID %q", id)
			}
			return service.ActivityDetail{
				Activity: service.Activity{
					Activity: domain.Activity{ID: id, Kind: "course", Number: "01", Tags: []string{}, IsDemo: true, Deadline: &start},
					Type:     "course", RegistrationState: "disabled",
				},
				Sessions: []domain.Session{},
			}, nil
		},
		course: func(id string) (service.CourseDetail, error) {
			return service.CourseDetail{
				CourseSummary: service.CourseSummary{Course: domain.Course{CourseRef: domain.CourseRef{ID: id}}},
				Lessons:       []service.Activity{}, PastLessons: []service.PastLesson{}, Homeworks: []struct{}{},
			}, nil
		},
		club: func(id string) (service.ClubDetail, error) {
			if id != "test-club" {
				t.Fatalf("unexpected club ID %q", id)
			}
			session := &domain.Session{ID: "event-1", StartsAt: start, EndsAt: start.Add(time.Hour)}
			return service.ClubDetail{
				Club:      domain.Club{ID: id, Tags: []string{}},
				NextEvent: &service.Activity{Activity: domain.Activity{ID: "event", Tags: []string{}}, Session: session},
			}, nil
		},
		similar: func(id string, limit int) ([]service.Activity, error) {
			want := map[string]int{"course": 3, "custom": 12}
			if limit != want[id] {
				t.Fatalf("unexpected similar args %q, %d", id, limit)
			}
			return []service.Activity{}, nil
		},
	}, nil, nil, nil, auth.Verifier{})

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
		list: func(_, _, _ string) (service.Listing, error) {
			return service.Listing{}, service.ErrCatalogUnavailable
		},
		activity: func(id string) (service.ActivityDetail, error) {
			if id == "broken" {
				return service.ActivityDetail{}, errors.New("private PostgreSQL error")
			}
			return service.ActivityDetail{}, domain.ErrResourceNotFound
		},
		course:  func(string) (service.CourseDetail, error) { return service.CourseDetail{}, domain.ErrResourceNotFound },
		club:    func(string) (service.ClubDetail, error) { return service.ClubDetail{}, domain.ErrResourceNotFound },
		similar: func(string, int) ([]service.Activity, error) { return nil, domain.ErrResourceNotFound },
	}, nil, nil, nil, auth.Verifier{})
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
		raw, err := json.Marshal(toActivityResponse(service.Activity{Activity: domain.Activity{Viewer: domain.ActivityViewer{Saved: saved}}}).Viewer)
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

func TestCatalogOptionalContentResponses(t *testing.T) {
	finder := &service.TeamFinder{Title: "Команда", Description: "Объявления", URL: "https://example.test/teams"}
	listing := toListingResponse(service.Listing{
		TeamFinder: finder,
		Wins: &service.Wins{
			SourceURL: "https://example.test/results", PrizeResults: 1, Since: 2026,
			Latest: []service.WinResult{{Event: "Хакатон", Track: "Go", Team: "Команда", Place: 1}},
		},
	})
	detail := toActivityDetailResponse(service.ActivityDetail{TeamFinder: finder, GuestPass: true})
	if listing.TeamFinder == nil || detail.TeamFinder == nil || *listing.TeamFinder != *detail.TeamFinder ||
		listing.TeamFinder.URL != finder.URL || !detail.GuestPass {
		t.Fatalf("catalog and activity optional content: %+v, %+v", listing.TeamFinder, detail.TeamFinder)
	}
	if listing.Wins == nil || listing.Wins.SourceURL != "https://example.test/results" ||
		listing.Wins.PrizeResults != 1 || len(listing.Wins.Latest) != 1 || listing.Wins.Latest[0].Place != 1 {
		t.Fatalf("wins: %+v", listing.Wins)
	}
}
