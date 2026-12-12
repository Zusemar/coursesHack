package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/auth"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

const healthTimeout = time.Second

type catalogReads interface {
	catalogReader
	myCoursesReader
}

type legacyReads interface {
	calendarReader
	homeStore
}

func NewRouter(ping func(context.Context) error, catalog catalogReads, legacy legacyReads, profiles profileService, participation participationActions, verifier auth.Verifier) http.Handler {
	router := chi.NewRouter()
	router.Use(middleware.RequestID, middleware.Logger, middleware.Recoverer)
	router.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), healthTimeout)
		defer cancel()

		response := struct {
			Status string `json:"status"`
		}{Status: "ok"}
		code := http.StatusOK
		if err := ping(ctx); err != nil {
			response.Status = "unavailable"
			code = http.StatusServiceUnavailable
		}

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(response)
	})

	public := router.With(authorize(verifier, false))
	mountCatalog(public, catalog)
	mountProfile(router, verifier, profiles)
	personal := router.With(authorize(verifier, true))
	mountActivityActions(personal, participation, catalog)
	mountCalendar(personal, legacy)
	mountHome(public, personal, legacy)
	return router
}

func writeAPIError(w http.ResponseWriter, status int, code, message string) {
	writeAPIJSON(w, status, struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	}{code, message})
}

func writeAPIJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	if w.Header().Get("Cache-Control") == "" {
		w.Header().Set("Cache-Control", "no-store")
	}
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
