package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"time"
	"unicode/utf8"

	"github.com/Zusemar/coursesHack/backend/internal/catalog"
	"github.com/go-chi/chi/v5"
)

type catalogReader interface {
	List(context.Context, string, string, string) (catalog.Listing, error)
	Activity(context.Context, string) (catalog.ActivityDetail, error)
	Course(context.Context, string) (catalog.CourseDetail, error)
	Club(context.Context, string) (catalog.ClubDetail, error)
	Similar(context.Context, string, int) ([]catalog.Activity, error)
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
			!utf8.ValidString(q) || utf8.RuneCountInString(q) > 120 || !catalog.ValidCategory(category) {
			return nil, errInvalidArgument
		}
		return store.List(ctx, q, category, scope)
	}))
	router.Get("/api/courses/{courseId}", catalogHandler(func(ctx context.Context, r *http.Request, _ url.Values) (any, error) {
		id, err := resourceID(r, "courseId")
		if err != nil {
			return nil, err
		}
		return store.Course(ctx, id)
	}))
	router.Get("/api/activities/{activityId}", catalogHandler(func(ctx context.Context, r *http.Request, _ url.Values) (any, error) {
		id, err := resourceID(r, "activityId")
		if err != nil {
			return nil, err
		}
		return store.Activity(ctx, id)
	}))
	router.Get("/api/clubs/{clubId}", catalogHandler(func(ctx context.Context, r *http.Request, _ url.Values) (any, error) {
		id, err := resourceID(r, "clubId")
		if err != nil {
			return nil, err
		}
		return store.Club(ctx, id)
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
		return store.Similar(ctx, id, limit)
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
		if len(r.Header.Values("Authorization")) > 0 {
			writeCatalogError(w, http.StatusUnauthorized, "AUTH_INVALID", "Доступен только гостевой просмотр")
			return
		}
		query, err := url.ParseQuery(r.URL.RawQuery)
		if err != nil {
			writeCatalogError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "Некорректный параметр запроса")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		result, err := read(ctx, r, query)
		switch {
		case err == nil:
			writeCatalogJSON(w, http.StatusOK, result)
		case errors.Is(err, errInvalidArgument):
			writeCatalogError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "Некорректный параметр запроса")
		case errors.Is(err, catalog.ErrNotFound):
			writeCatalogError(w, http.StatusNotFound, "NOT_FOUND", "Карточка не найдена")
		case errors.Is(err, catalog.ErrUnavailable):
			log.Printf("catalog: %v", err)
			writeCatalogError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "Каталог временно недоступен")
		default:
			log.Printf("catalog: %v", err)
			writeCatalogError(w, http.StatusInternalServerError, "INTERNAL", "Не удалось загрузить каталог")
		}
	}
}

func writeCatalogError(w http.ResponseWriter, status int, code, message string) {
	writeCatalogJSON(w, status, struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	}{code, message})
}

func writeCatalogJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
