package httpapi

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type analyticsStore interface {
	RecordSignal(context.Context, int64, string, string, string) error
}

func WithAnalytics(store analyticsStore) Module {
	return func(_, personal chi.Router) {
		personal.Post("/api/me/analytics/{entity}/{id}/{action}", func(w http.ResponseWriter, r *http.Request) {
			entity, id, action := chi.URLParam(r, "entity"), chi.URLParam(r, "id"), chi.URLParam(r, "action")
			valid := (entity == "activity" || entity == "course") && (action == "view" || action == "impression") ||
				entity == "activity" && (action == "outbound" || action == "save")
			if entity == "app" && action == "open" {
				switch id {
				case "launch", "home", "catalog", "my", "profile", "mentors", "stats", "credits":
					valid = true
				}
			}
			if !valid || len(id) > 100 || hasRequestBody(r) || r.URL.RawQuery != "" {
				writeAPIError(w, 400, "INVALID_ARGUMENT", "Недопустимый сигнал")
				return
			}
			ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
			defer cancel()
			if err := store.RecordSignal(ctx, requestIdentity(ctx).ID, entity, id, action); err != nil {
				writeAPIError(w, 500, "INTERNAL", "Не удалось сохранить действие")
				return
			}
			w.WriteHeader(204)
		})
	}
}
