package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

const healthTimeout = time.Second

type catalogReads interface {
	catalogReader
	myCoursesReader
}

type studentFeedActions interface {
	calendarReader
	checkinOptionsReader
	homeStore
}

// Module mounts an optional group of routes on the public and personal routers.
type Module func(public, personal chi.Router)

func NewRouter(ping func(context.Context) error, catalog catalogReads, feed studentFeedActions, profiles profileService, participation participationActions, verifier authenticator, modules ...Module) http.Handler {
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

		writeAPIJSON(w, code, response)
	})

	public := router.With(authorize(verifier, false))
	mountCatalog(public, catalog)
	mountMentors(public)
	personal := router.With(authorize(verifier, true))
	mountProfile(public, personal, profiles)
	mountActivityActions(personal, participation, catalog)
	mountCalendar(personal, feed)
	mountCheckinOptions(personal, feed)
	mountHome(public, personal, feed)
	for _, module := range modules {
		module(public, personal)
	}
	return router
}
