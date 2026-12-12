package httpapi

import (
	"context"
	"errors"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"time"
	"unicode/utf8"

	"github.com/Zusemar/coursesHack/backend/internal/auth"
	"github.com/Zusemar/coursesHack/backend/internal/domain"
	"github.com/Zusemar/coursesHack/backend/internal/service"
	"github.com/go-chi/chi/v5"
)

type catalogReader interface {
	List(context.Context, int64, string, string, string) (service.Listing, error)
	Activity(context.Context, int64, string) (service.ActivityDetail, error)
	Course(context.Context, int64, string) (service.CourseDetail, error)
	Club(context.Context, int64, string) (service.ClubDetail, error)
	Similar(context.Context, int64, string, int) ([]service.Activity, error)
}

var (
	slug    = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	integer = regexp.MustCompile(`^[0-9]+$`)
)

type readCatalog func(context.Context, *http.Request, url.Values) (any, error)

var errInvalidArgument = errors.New("invalid catalog argument")

func mountCatalog(router chi.Router, store catalogReader) {
	router.Get("/api/catalog", catalogHandler(func(ctx context.Context, r *http.Request, query url.Values) (any, error) {
		q, category, scope := query.Get("q"), query.Get("category"), query.Get("scope")
		if len(query["q"]) > 1 || len(query["category"]) > 1 || len(query["scope"]) > 1 ||
			(scope != "" && scope != "misis" && scope != "external") ||
			!utf8.ValidString(q) || utf8.RuneCountInString(q) > 120 || !service.ValidCategory(category) {
			return nil, errInvalidArgument
		}
		result, err := store.List(ctx, auth.FromContext(ctx).ID, q, category, scope)
		return toListingResponse(result), err
	}))
	router.Get("/api/courses/{courseId}", catalogHandler(func(ctx context.Context, r *http.Request, _ url.Values) (any, error) {
		id, err := resourceID(r, "courseId")
		if err != nil {
			return nil, err
		}
		result, err := store.Course(ctx, auth.FromContext(ctx).ID, id)
		return toCourseDetailResponse(result), err
	}))
	router.Get("/api/activities/{activityId}", catalogHandler(func(ctx context.Context, r *http.Request, _ url.Values) (any, error) {
		id, err := resourceID(r, "activityId")
		if err != nil {
			return nil, err
		}
		result, err := store.Activity(ctx, auth.FromContext(ctx).ID, id)
		return toActivityDetailResponse(result), err
	}))
	router.Get("/api/clubs/{clubId}", catalogHandler(func(ctx context.Context, r *http.Request, _ url.Values) (any, error) {
		id, err := resourceID(r, "clubId")
		if err != nil {
			return nil, err
		}
		result, err := store.Club(ctx, auth.FromContext(ctx).ID, id)
		return toClubDetailResponse(result), err
	}))
	router.Get("/api/activities/{activityId}/similar", catalogHandler(func(ctx context.Context, r *http.Request, query url.Values) (any, error) {
		id, err := resourceID(r, "activityId")
		if err != nil {
			return nil, err
		}
		limit := 3
		if query.Has("limit") {
			raw := query.Get("limit")
			limit, err = strconv.Atoi(raw)
			if len(query["limit"]) != 1 || err != nil || limit < 1 || limit > 12 || !integer.MatchString(raw) {
				return nil, errInvalidArgument
			}
		}
		result, err := store.Similar(ctx, auth.FromContext(ctx).ID, id, limit)
		return mapResponses(result, toActivityResponse), err
	}))
}

func resourceID(r *http.Request, name string) (string, error) {
	id := chi.URLParam(r, name)
	if len(id) > 100 || !slug.MatchString(id) {
		return "", errInvalidArgument
	}
	return id, nil
}

func catalogHandler(read readCatalog) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		query, err := url.ParseQuery(r.URL.RawQuery)
		if err != nil {
			writeAPIError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "Некорректный параметр запроса")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		result, err := read(ctx, r, query)
		switch {
		case err == nil:
			writeAPIJSON(w, http.StatusOK, result)
		case errors.Is(err, errInvalidArgument):
			writeAPIError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "Некорректный параметр запроса")
		case errors.Is(err, domain.ErrResourceNotFound):
			writeAPIError(w, http.StatusNotFound, "NOT_FOUND", "Карточка не найдена")
		case errors.Is(err, service.ErrCatalogUnavailable):
			log.Printf("catalog: %v", err)
			writeAPIError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "Каталог временно недоступен")
		default:
			log.Printf("catalog: %v", err)
			writeAPIError(w, http.StatusInternalServerError, "INTERNAL", "Не удалось загрузить каталог")
		}
	}
}
