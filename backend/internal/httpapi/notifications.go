package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
	"github.com/Zusemar/coursesHack/backend/internal/service"
	"github.com/go-chi/chi/v5"
)

type notificationSettingsStore interface {
	Settings(ctx context.Context, userID int64) (service.NotificationSettings, error)
	SetEnabled(ctx context.Context, user domain.Identity, enabled bool) (service.NotificationSettings, error)
}

type deliveryResponse struct {
	Kind      string     `json:"kind"`
	Text      string     `json:"text"`
	Status    string     `json:"status"`
	CreatedAt time.Time  `json:"createdAt"`
	SentAt    *time.Time `json:"sentAt"`
}

type notificationSettingsResponse struct {
	Enabled   bool               `json:"enabled"`
	Available bool               `json:"available"`
	Recent    []deliveryResponse `json:"recent"`
}

type notificationSettingsRequest struct {
	Enabled *bool `json:"enabled"`
}

// WithNotifications mounts GET and PUT /api/me/notifications.
func WithNotifications(store notificationSettingsStore) Module {
	return func(_, personal chi.Router) {
		personal.Get("/api/me/notifications", func(w http.ResponseWriter, r *http.Request) {
			if r.URL.RawQuery != "" || hasRequestBody(r) {
				writeAPIError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "Запрос не принимает параметров")
				return
			}
			ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
			defer cancel()
			result, err := store.Settings(ctx, requestIdentity(ctx).ID)
			writeNotificationSettings(w, result, err)
		})
		personal.Put("/api/me/notifications", func(w http.ResponseWriter, r *http.Request) {
			if r.URL.RawQuery != "" {
				writeAPIError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "Запрос не принимает параметров")
				return
			}
			decoder, ok := strictJSONDecoder(w, r, 1024)
			if !ok {
				return
			}
			var body notificationSettingsRequest
			if err := decoder.Decode(&body); err != nil || body.Enabled == nil || decoder.Decode(new(json.RawMessage)) != io.EOF {
				writeAPIError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "Передайте {\"enabled\": true|false}")
				return
			}
			ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
			defer cancel()
			result, err := store.SetEnabled(ctx, requestIdentity(ctx), *body.Enabled)
			writeNotificationSettings(w, result, err)
		})
	}
}

func writeNotificationSettings(w http.ResponseWriter, result service.NotificationSettings, err error) {
	switch {
	case err == nil:
		recent := make([]deliveryResponse, len(result.Recent))
		for i, item := range result.Recent {
			recent[i] = deliveryResponse(item)
		}
		writeAPIJSON(w, http.StatusOK, notificationSettingsResponse{Enabled: result.Enabled, Available: result.Available, Recent: recent})
	case errors.Is(err, service.ErrNotificationsUnavailable):
		log.Printf("notifications: %v", err)
		writeAPIError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "Настройки уведомлений временно недоступны")
	default:
		log.Printf("notifications: %v", err)
		writeAPIError(w, http.StatusInternalServerError, "INTERNAL", "Не удалось сохранить настройки уведомлений")
	}
}
