package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/auth"
)

func TestHealth(t *testing.T) {
	for _, tc := range []struct {
		name       string
		pingErr    error
		wantStatus int
		wantBody   string
	}{
		{"database ready", nil, http.StatusOK, "{\"status\":\"ok\"}\n"},
		{"database unavailable", errors.New("internal connection details"), http.StatusServiceUnavailable, "{\"status\":\"unavailable\"}\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			router := NewRouter(func(ctx context.Context) error {
				deadline, ok := ctx.Deadline()
				if !ok || time.Until(deadline) > healthTimeout {
					t.Fatal("expected a bounded PostgreSQL ping")
				}
				return tc.pingErr
			}, nil, nil, nil, nil, auth.Verifier{})
			res := httptest.NewRecorder()
			router.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/health", nil))

			if res.Code != tc.wantStatus || res.Body.String() != tc.wantBody {
				t.Errorf("got %d %q, want %d %q", res.Code, res.Body, tc.wantStatus, tc.wantBody)
			}
			if got := res.Header().Get("Content-Type"); got != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", got)
			}
			if got := res.Header().Get("Cache-Control"); got != "no-store" {
				t.Errorf("Cache-Control = %q, want no-store", got)
			}
		})
	}
}

func TestRouterRejectsUnsupportedRequests(t *testing.T) {
	router := NewRouter(func(context.Context) error {
		t.Fatal("unexpected database ping")
		return nil
	}, nil, nil, nil, nil, auth.Verifier{})
	for _, tc := range []struct {
		method, path string
		wantStatus   int
	}{
		{http.MethodPost, "/health", http.StatusMethodNotAllowed},
		{http.MethodGet, "/missing", http.StatusNotFound},
	} {
		res := httptest.NewRecorder()
		router.ServeHTTP(res, httptest.NewRequest(tc.method, tc.path, nil))
		if res.Code != tc.wantStatus {
			t.Errorf("%s %s: got %d, want %d", tc.method, tc.path, res.Code, tc.wantStatus)
		}
	}
}
