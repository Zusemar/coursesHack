package httpapi

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strconv"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
	"github.com/Zusemar/coursesHack/backend/internal/service"
	"github.com/go-chi/chi/v5"
)

type homeStore interface {
	Home(context.Context, int64) (service.Home, error)
	Recommendations(context.Context, int64, int) ([]service.Recommendation, error)
	SetRecommendationHidden(context.Context, domain.Identity, string, bool) error
}

func mountHome(public, personal chi.Router, store homeStore) {
	public.Get("/api/home", catalogHandler(func(ctx context.Context, r *http.Request, query url.Values) (any, error) {
		if len(query) != 0 || hasRequestBody(r) {
			return nil, errInvalidArgument
		}
		result, err := store.Home(ctx, requestIdentity(ctx).ID)
		return toHomeResponse(result), err
	}))
	personal.Get("/api/me/recommendations", catalogHandler(func(ctx context.Context, r *http.Request, query url.Values) (any, error) {
		if hasRequestBody(r) {
			return nil, errInvalidArgument
		}
		limit := service.HomeRecommendationLimit
		if len(query) != 0 {
			raw := query.Get("limit")
			var err error
			limit, err = strconv.Atoi(raw)
			if len(query) != 1 || len(query["limit"]) != 1 || err != nil || !integer.MatchString(raw) || limit < 1 || limit > 20 {
				return nil, errInvalidArgument
			}
		}
		result, err := store.Recommendations(ctx, requestIdentity(ctx).ID, limit)
		return mapResponses(result, toRecommendationResponse), err
	}))
	personal.Post("/api/me/recommendations/{activityId}/feedback", func(w http.ResponseWriter, r *http.Request) {
		id, err := resourceID(r, "activityId")
		if err != nil || r.URL.RawQuery != "" {
			writeActivityActionError(w, errInvalidArgument)
			return
		}
		decoder, ok := strictJSONDecoder(w, r, 1024)
		if !ok {
			return
		}
		var body recommendationFeedbackRequest
		if err := decoder.Decode(&body); err != nil || (body.Action != "not_interested" && body.Action != "undo") ||
			decoder.Decode(new(json.RawMessage)) != io.EOF {
			writeActivityActionError(w, errInvalidArgument)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
		defer cancel()
		result, status, err := removedLink(store.SetRecommendationHidden(ctx, requestIdentity(ctx), id, body.Action == "not_interested"))
		if err != nil {
			writeActivityActionError(w, err)
			return
		}
		writeAPIJSON(w, status, result)
	})
}
