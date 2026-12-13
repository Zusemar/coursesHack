package httpapi

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/service"
	"github.com/go-chi/chi/v5"
)

type analyticsStore interface {
	service.ReportReader
	RecordSignal(context.Context, int64, string, string, string) error
}

func WithAnalytics(store analyticsStore, zone *time.Location, allowed map[int64]bool) Module {
	return func(_, personal chi.Router) {
		canExport := func(r *http.Request) bool {
			scheme, _, _ := strings.Cut(r.Header.Get("Authorization"), " ")
			return strings.EqualFold(scheme, "tma") && allowed[requestIdentity(r.Context()).ID]
		}
		personal.Get("/api/me/analytics-access", func(w http.ResponseWriter, r *http.Request) {
			writeAPIJSON(w, 200, map[string]bool{"export": canExport(r)})
		})
		personal.Get("/api/directorate/analytics/export", func(w http.ResponseWriter, r *http.Request) {
			if !canExport(r) {
				writeAPIError(w, 403, "FORBIDDEN", "Нет доступа к отчёту")
				return
			}
			q, err := url.ParseQuery(r.URL.RawQuery)
			from, to := q.Get("from"), q.Get("to")
			window, invalid := service.ParseReportWindow(from, to, zone)
			if err != nil || invalid != nil || len(q) != 2 || len(q["from"]) != 1 || len(q["to"]) != 1 || hasRequestBody(r) {
				writeAPIError(w, 400, "INVALID_ARGUMENT", "Укажите период до 366 дней")
				return
			}
			ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
			defer cancel()
			data, err := window.CSV(ctx, store)
			if err != nil {
				writeAPIError(w, 500, "INTERNAL", "Не удалось сформировать отчёт")
				return
			}
			w.Header().Set("Content-Type", "text/csv; charset=utf-8")
			w.Header().Set("Content-Disposition", "attachment; filename=itam-"+from+"-"+to+".csv")
			w.Write(data)
		})
		personal.Post("/api/me/analytics/{entity}/{id}/{action}", func(w http.ResponseWriter, r *http.Request) {
			entity, id, action := chi.URLParam(r, "entity"), chi.URLParam(r, "id"), chi.URLParam(r, "action")
			if (entity != "activity" && entity != "course") || len(id) > 100 || (action != "view" && !(action == "outbound" && entity == "activity")) || hasRequestBody(r) || r.URL.RawQuery != "" {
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
