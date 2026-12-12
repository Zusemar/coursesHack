package httpapi

import (
	"context"
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/auth"
	"github.com/Zusemar/coursesHack/backend/internal/catalog"
	"github.com/go-chi/chi/v5"
)

type homeStore interface {
	Home(context.Context) (catalog.Home, error)
	Recommendations(context.Context, int) ([]catalog.Recommendation, error)
	SetRecommendationHidden(context.Context, auth.Identity, string, bool) error
}

func mountHome(public, personal chi.Router, store homeStore) {
	public.Get("/api/home", catalogHandler(func(ctx context.Context, r *http.Request, query url.Values) (any, error) {
		if len(query) != 0 || hasRequestBody(r) {
			return nil, errInvalidArgument
		}
		result, err := store.Home(ctx)
		return toHomeResponse(result), err
	}))
	personal.Get("/api/me/recommendations", catalogHandler(func(ctx context.Context, r *http.Request, query url.Values) (any, error) {
		if hasRequestBody(r) {
			return nil, errInvalidArgument
		}
		limit := catalog.HomeRecommendationLimit
		if len(query) != 0 {
			raw := query.Get("limit")
			var err error
			limit, err = strconv.Atoi(raw)
			if len(query) != 1 || len(query["limit"]) != 1 || err != nil || !integer.MatchString(raw) || limit < 1 || limit > 20 {
				return nil, errInvalidArgument
			}
		}
		result, err := store.Recommendations(ctx, limit)
		return mapResponses(result, toRecommendationResponse), err
	}))
	personal.Post("/api/me/recommendations/{activityId}/feedback", func(w http.ResponseWriter, r *http.Request) {
		id, err := resourceID(r, "activityId")
		if err != nil || r.URL.RawQuery != "" {
			writeActivityActionError(w, errInvalidArgument)
			return
		}
		contentType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || contentType != "application/json" {
			writeAPIError(w, http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE", "Отправьте данные как application/json")
			return
		}
		var body struct {
			Action string `json:"action"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&body); err != nil || (body.Action != "not_interested" && body.Action != "undo") ||
			decoder.Decode(new(json.RawMessage)) != io.EOF {
			writeActivityActionError(w, errInvalidArgument)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		result, status, err := removedLink(store.SetRecommendationHidden(ctx, auth.FromContext(ctx), id, body.Action == "not_interested"))
		if err != nil {
			writeActivityActionError(w, err)
			return
		}
		writeAPIJSON(w, status, result)
	})
}
