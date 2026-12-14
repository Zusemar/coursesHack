package httpapi

import (
	"context"
	"errors"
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

type reportSender interface {
	SendDocument(context.Context, int64, string, []byte, string) error
}

func WithAnalytics(store analyticsStore, zone *time.Location, allowed map[int64]bool, sender reportSender) Module {
	return func(_, personal chi.Router) {
		canExport := func(r *http.Request) bool {
			scheme, _, _ := strings.Cut(r.Header.Get("Authorization"), " ")
			return strings.EqualFold(scheme, "tma") && allowed[requestIdentity(r.Context()).ID]
		}
		personal.Get("/api/me/analytics-access", func(w http.ResponseWriter, r *http.Request) {
			writeAPIJSON(w, 200, map[string]bool{"export": canExport(r)})
		})
		handleReport := func(w http.ResponseWriter, r *http.Request) {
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
			data, caption, err := window.Export(ctx, store)
			if err != nil {
				writeAPIError(w, 500, "INTERNAL", "Не удалось сформировать отчёт")
				return
			}
			filename := "itam-" + from + "-" + to + ".csv"
			if r.Method == http.MethodPost {
				// Only the verified Telegram user can receive their own export.
				sendCtx, stop := context.WithTimeout(r.Context(), 5*time.Second)
				defer stop()
				err = sender.SendDocument(sendCtx, requestIdentity(r.Context()).ID, filename, data, caption)
				if errors.Is(err, service.ErrRecipientUnavailable) {
					writeAPIError(w, 409, "CHAT_UNAVAILABLE", "Откройте чат с ботом и нажмите «Старт» или скачайте CSV здесь.")
					return
				}
				if err != nil {
					writeAPIError(w, 502, "DELIVERY_FAILED", "Не удалось подтвердить отправку. Проверьте чат или скачайте CSV здесь.")
					return
				}
				writeAPIJSON(w, 200, map[string]bool{"sent": true})
				return
			}
			w.Header().Set("Content-Type", "text/csv; charset=utf-8")
			w.Header().Set("Content-Disposition", "attachment; filename="+filename)
			w.Write(data)
		}
		personal.Get("/api/directorate/analytics/export", handleReport)
		personal.Post("/api/directorate/analytics/send", handleReport)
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
