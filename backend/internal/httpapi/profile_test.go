package httpapi

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/Zusemar/coursesHack/backend/internal/domain"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/auth"
	"github.com/Zusemar/coursesHack/backend/internal/repository/postgres"
	"github.com/Zusemar/coursesHack/backend/internal/service"
	"github.com/Zusemar/coursesHack/backend/migrations"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const testBotToken = "fake-test-bot-token"

func testAuthenticator(botToken, devToken string) service.Authenticator {
	return service.NewAuthenticator(auth.NewTelegramVerifier(botToken), auth.NewDevVerifier(devToken))
}

func signedIdentity(user domain.Identity, at time.Time) string {
	rawUser, _ := json.Marshal(struct {
		ID        int64  `json:"id"`
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
	}{user.ID, user.FirstName, user.LastName})
	fields := url.Values{"auth_date": {strconv.FormatInt(at.Unix(), 10)}, "user": {string(rawUser)}}
	key := hmac.New(sha256.New, []byte("WebAppData"))
	key.Write([]byte(testBotToken))
	hash := hmac.New(sha256.New, key.Sum(nil))
	hash.Write([]byte("auth_date=" + fields.Get("auth_date") + "\nuser=" + fields.Get("user")))
	fields.Set("hash", hex.EncodeToString(hash.Sum(nil)))
	return "tma " + fields.Encode()
}

func profileRequest(router http.Handler, method, path, contentType, body string, headers ...string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	for _, header := range headers {
		req.Header.Add("Authorization", header)
	}
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)
	return res
}

func requireAPIError(t *testing.T, res *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	var body struct{ Code string }
	if res.Code != status || json.Unmarshal(res.Body.Bytes(), &body) != nil || body.Code != code {
		t.Fatalf("got %d %s, want %d %s", res.Code, res.Body.String(), status, code)
	}
}

func TestAuthorizationMiddleware(t *testing.T) {
	now := time.Now()
	user := domain.Identity{ID: 309, FirstName: "Имя"}
	valid := signedIdentity(user, now)
	expired := signedIdentity(user, now.Add(-25*time.Hour))
	devToken := strings.Repeat("c", 32)
	for _, tc := range []struct {
		name       string
		required   bool
		headers    []string
		wantStatus int
		wantCode   string
		wantID     int64
	}{
		{"anonymous optional", false, nil, 204, "", 0},
		{"anonymous protected", true, nil, 401, "AUTH_REQUIRED", 0},
		{"valid protected", true, []string{valid}, 204, "", 309},
		{"valid optional", false, []string{valid}, 204, "", 309},
		{"expired optional", false, []string{expired}, 401, "AUTH_EXPIRED", 0},
		{"expired protected", true, []string{expired}, 401, "AUTH_EXPIRED", 0},
		{"invalid", false, []string{"tma user_id=309"}, 401, "AUTH_INVALID", 0},
		{"empty header", false, []string{""}, 401, "AUTH_INVALID", 0},
		{"duplicate header", true, []string{valid, valid}, 401, "AUTH_INVALID", 0},
		{"dev token", true, []string{"dev " + devToken}, 204, "", 1 << 52},
	} {
		t.Run(tc.name, func(t *testing.T) {
			called := false
			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				called = true
				got := requestIdentity(r.Context())
				if got.ID != tc.wantID {
					t.Fatalf("unexpected identity %+v", got)
				}
				w.WriteHeader(http.StatusNoContent)
			})
			router := authorize(testAuthenticator(testBotToken, devToken), tc.required)(handler)
			res := profileRequest(router, "GET", "/api/me?user_id=888", "", "", tc.headers...)
			if tc.wantCode != "" {
				requireAPIError(t, res, tc.wantStatus, tc.wantCode)
			}
			if res.Code != tc.wantStatus || called != (tc.wantStatus == 204) {
				t.Fatalf("status = %d, next handler called = %t", res.Code, called)
			}
			if (len(tc.headers) != 0 || tc.required) && res.Header().Get("Cache-Control") != "private, no-store" {
				t.Fatal("missing private response cache policy")
			}
		})
	}
}

func TestProfileRequestValidation(t *testing.T) {
	router := NewRouter(nil, nil, nil, nil, nil, testAuthenticator(testBotToken, ""))
	header := signedIdentity(domain.Identity{ID: 309, FirstName: "Имя"}, time.Now())
	for _, tc := range []struct {
		name, contentType, body string
		status                  int
		code                    string
	}{
		{"unsupported type", "text/plain", `{"interests":[]}`, 415, "UNSUPPORTED_MEDIA_TYPE"},
		{"missing type", "", `{"interests":[]}`, 415, "UNSUPPORTED_MEDIA_TYPE"},
		{"malformed media type", "application/json; =", `{"interests":[]}`, 415, "UNSUPPORTED_MEDIA_TYPE"},
		{"malformed JSON", "application/json", `{"interests":[}`, 400, "INVALID_ARGUMENT"},
		{"missing interests", "application/json", `{}`, 400, "INVALID_ARGUMENT"},
		{"null interests", "application/json", `{"interests":null}`, 400, "INVALID_ARGUMENT"},
		{"null item", "application/json", `{"interests":[null]}`, 400, "INVALID_ARGUMENT"},
		{"null byte", "application/json", `{"interests":["x\u0000"]}`, 400, "INVALID_ARGUMENT"},
		{"non-string item", "application/json", `{"interests":[9]}`, 400, "INVALID_ARGUMENT"},
		{"client ID", "application/json", `{"interests":[],"userId":"99"}`, 400, "INVALID_ARGUMENT"},
		{"trailing JSON", "application/json", `{"interests":[]}{}`, 400, "INVALID_ARGUMENT"},
		{"too many values", "application/json", `{"interests":[` + strings.Repeat(`"Go",`, 20) + `"Go"]}`, 400, "INVALID_ARGUMENT"},
		{"oversized JSON", "application/json", `{"interests":[]}` + strings.Repeat(" ", 8192), 400, "INVALID_ARGUMENT"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := profileRequest(router, "PUT", "/api/me/interests", tc.contentType, tc.body, header)
			requireAPIError(t, res, tc.status, tc.code)
		})
	}
	requireAPIError(t, profileRequest(router, "PUT", "/api/me/interests", "", ""), 401, "AUTH_REQUIRED")
}

func TestOnboardingRequestValidation(t *testing.T) {
	router := NewRouter(nil, nil, nil, service.NewProfile(nil), nil, testAuthenticator(testBotToken, ""))
	header := signedIdentity(domain.Identity{ID: 309, FirstName: "Тест"}, time.Now())
	for _, path := range []string{"/api/me/onboarding", "/api/me/onboarding/step", "/api/me/education"} {
		requireAPIError(t, profileRequest(router, "PUT", path, "", ""), 401, "AUTH_REQUIRED")
		requireAPIError(t, profileRequest(router, "PUT", path, "text/plain", "{}", header), 415, "UNSUPPORTED_MEDIA_TYPE")
		requireAPIError(t, profileRequest(router, "PUT", path+"?userId=2", "application/json", "{}", header), 400, "INVALID_ARGUMENT")
	}
	for _, tc := range []struct{ path, body string }{
		{"onboarding/step", `{"step":"done"}`},
		{"onboarding", `{"fromMisis":true}`},
		{"onboarding", `{"skip":true,"interests":[]}`},
		{"education", `{"fromMisis":true,"institute":"x\u0000"}`},
		{"education", `{"fromMisis":true,"group":"IT-25-1"}`},
		{"onboarding", `{"interests":[],"fromMisis":null}`},
		{"onboarding", `{"interests":[""],"fromMisis":false}`},
		{"education", `{"fromMisis":"false"}`},
		{"education", `{"fromMisis":false,"university":"Вуз\u0000"}`},
		{"education", `{"fromMisis":false,"university":"` + strings.Repeat("Я", 121) + `"}`},
		{"education", `{"fromMisis":false,"userId":"2"}`},
	} {
		res := profileRequest(router, "PUT", "/api/me/"+tc.path, "application/json", tc.body, header)
		requireAPIError(t, res, 400, "INVALID_ARGUMENT")
	}
}

func postgresTestConfig(t *testing.T, env, schemaPrefix string) *pgxpool.Config {
	t.Helper()
	cfg := postgresTestSchema(t, env, schemaPrefix)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := migrations.Up(ctx, cfg.ConnConfig); err != nil {
		t.Fatal(err)
	}
	return cfg
}

func postgresTestSchema(t *testing.T, env, schemaPrefix string) *pgxpool.Config {
	t.Helper()
	dsn := os.Getenv(env)
	if dsn == "" {
		t.Skipf("set %s to run PostgreSQL integration tests", env)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatalf("invalid %s", env)
	}
	admin, err := pgx.ConnectConfig(ctx, cfg.ConnConfig)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = admin.Close(context.Background()) })

	schema := pgx.Identifier{schemaPrefix + "_" + strconv.FormatInt(time.Now().UnixNano(), 10)}.Sanitize()
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := admin.Exec(cleanup, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Error(err)
		}
	})
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	return cfg
}

func newTestProfile(pool *pgxpool.Pool) *service.Profile {
	return service.NewProfile(postgres.NewProfileRepository(pool))
}

func newTestRouter(pool *pgxpool.Pool, verifier authenticator) http.Handler {
	participation := service.NewParticipation(postgres.NewParticipationRepository(pool))
	repository := postgres.NewCatalogRepository(pool)
	return NewRouter(pool.Ping, service.NewCatalog(repository), service.NewStudentFeed(repository), newTestProfile(pool), participation, verifier)
}

func TestPostgresProfile(t *testing.T) {
	cfg := postgresTestConfig(t, "PROFILE_TEST_DATABASE_URL", "profile_test")
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	devToken := strings.Repeat("b", 32)
	router := newTestRouter(pool, testAuthenticator(testBotToken, devToken))
	now := time.Now().Add(-time.Minute)
	user := domain.Identity{ID: 4294967300, FirstName: "Тест", LastName: "Первый"}
	oldLogin := signedIdentity(user, now)
	otherLogin := signedIdentity(domain.Identity{ID: 4294967301, FirstName: "Другой"}, now)
	getMe := func(header string) profileResponse {
		t.Helper()
		res := profileRequest(router, "GET", "/api/me?user_id=4294967301", "", "", header)
		var got profileResponse
		if res.Code != 200 || json.Unmarshal(res.Body.Bytes(), &got) != nil || got.Interests == nil {
			t.Fatalf("GET me: %d %s", res.Code, res.Body.String())
		}
		if res.Header().Get("Cache-Control") != "private, no-store" {
			t.Fatal("profile response must be private")
		}
		return got
	}
	put := func(header, body string) *httptest.ResponseRecorder {
		return profileRequest(router, "PUT", "/api/me/interests", "application/json; charset=utf-8", body, header)
	}
	checkLabels := func(res *httptest.ResponseRecorder, want []string) {
		t.Helper()
		var got []string
		if res.Code != 200 || json.Unmarshal(res.Body.Bytes(), &got) != nil || got == nil || !slices.Equal(got, want) {
			t.Fatalf("got %d %s, want %q", res.Code, res.Body.String(), want)
		}
	}

	requireAPIError(t, profileRequest(router, "GET", "/api/me?user_id=4294967300", "", ""), 401, "AUTH_REQUIRED")
	options := []string{"Дизайн", "Figma", "Фронтенд", "Backend", "Go", "ML", "Аналитика", "Геймдев", "Хакатоны", "Карьера", "Алгоритмы", "Безопасность", "Робототехника"}
	checkLabels(profileRequest(router, "GET", "/api/interest-options", "", ""), options)
	checkLabels(profileRequest(router, "GET", "/api/interest-options", "", "", oldLogin), options)
	requireAPIError(t, profileRequest(router, "GET", "/api/interest-options", "", "", "tma bad"), 401, "AUTH_INVALID")
	if res := profileRequest(router, "GET", "/api/catalog", "", "", oldLogin); res.Code != 200 {
		t.Fatalf("authenticated catalog: %d %s", res.Code, res.Body.String())
	}

	var count int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM users").Scan(&count); err != nil || count != 0 {
		t.Fatalf("public routes must not create users: count=%d err=%v", count, err)
	}
	response := profileRequest(router, "GET", "/api/me", "", "", oldLogin)
	const expectedProfile = `{"id":"4294967300","firstName":"Тест","lastName":"Первый","role":"Участник ITAM","interests":[],"onboarded":false,"onboardingStep":"welcome","fromMisis":true,"university":"","institute":null,"group":""}`
	var actual, expected map[string]any
	if response.Code != http.StatusOK || json.Unmarshal(response.Body.Bytes(), &actual) != nil ||
		json.Unmarshal([]byte(expectedProfile), &expected) != nil || !reflect.DeepEqual(actual, expected) {
		t.Fatalf("profile JSON contract: got %d %s, want %s", response.Code, response.Body.String(), expectedProfile)
	}
	got := getMe(oldLogin)
	if got.ID != "4294967300" || got.FirstName != "Тест" || got.LastName != "Первый" || got.Role != "Участник ITAM" || len(got.Interests) != 0 {
		t.Fatalf("unexpected initial profile %+v", got)
	}

	// A first authorized write can also create the profile.
	checkLabels(put(otherLogin, `{"interests":["ML"]}`), []string{"ML"})
	checkLabels(put(oldLogin, `{"interests":["Go","Дизайн","Go"]}`), []string{"Дизайн", "Go"})
	requireAPIError(t, put(oldLogin, `{"interests":["Figma","Неизвестный"]}`), 400, "INVALID_ARGUMENT")

	user.FirstName, user.LastName = "Новое имя", ""
	newLogin := signedIdentity(user, now.Add(time.Second))
	for _, header := range []string{newLogin, oldLogin} {
		got = getMe(header)
		if got.FirstName != user.FirstName || got.LastName != "" || !slices.Equal(got.Interests, []string{"Дизайн", "Go"}) {
			t.Fatalf("updated user lost names or preferences: %+v", got)
		}
	}
	if other := getMe(otherLogin); other.ID != "4294967301" || !slices.Equal(other.Interests, []string{"ML"}) {
		t.Fatalf("preferences crossed accounts: %+v", other)
	}

	updates := []string{`{"interests":["Figma","Backend"]}`, `{"interests":["Go","Карьера"]}`}
	done := make(chan *httptest.ResponseRecorder, len(updates))
	for _, update := range updates {
		go func() { done <- put(newLogin, update) }()
	}
	for range updates {
		if res := <-done; res.Code != 200 {
			t.Fatalf("concurrent update: %d %s", res.Code, res.Body.String())
		}
	}
	got = getMe(newLogin)
	if !slices.Equal(got.Interests, []string{"Figma", "Backend"}) && !slices.Equal(got.Interests, []string{"Go", "Карьера"}) {
		t.Fatalf("concurrent updates mixed sets: %+v", got)
	}
	checkLabels(put(newLogin, `{"interests":[]}`), []string{})
	if got = getMe(newLogin); len(got.Interests) != 0 {
		t.Fatalf("selection was not cleared: %+v", got)
	}

	dev := getMe("dev " + devToken)
	if dev.ID != "4503599627370496" || len(dev.Interests) != 0 {
		t.Fatalf("unexpected dev profile %+v", dev)
	}
	production := NewRouter(nil, nil, nil, newTestProfile(pool), nil, testAuthenticator(testBotToken, ""))
	requireAPIError(t, profileRequest(production, "GET", "/api/me", "", "", "dev "+devToken), 401, "AUTH_INVALID")

	if err := pool.QueryRow(ctx, "SELECT count(*) FROM users").Scan(&count); err != nil || count != 3 {
		t.Fatalf("expected two Telegram profiles and one local profile: count=%d err=%v", count, err)
	}
}

func TestPostgresOnboarding(t *testing.T) {
	cfg := postgresTestConfig(t, "PROFILE_TEST_DATABASE_URL", "onboarding_test")
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if _, err := pool.Exec(ctx, homeFixture); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `
		UPDATE activity_sessions SET guest_pass_required = true WHERE id IN ('go-meetup', 'expired');
		INSERT INTO activity_sessions (id, activity_id, starts_at, ends_at, guest_pass_required)
		VALUES ('external-session', 'go-deadline', now() + interval '1 day', now() + interval '2 days', true);
	`); err != nil {
		t.Fatal(err)
	}

	router := newTestRouter(pool, testAuthenticator(testBotToken, ""))
	identity := domain.Identity{ID: 301, FirstName: "Алиса"}
	alice := signedIdentity(identity, time.Now().Add(-time.Minute))
	aliceAgain := signedIdentity(identity, time.Now())
	bob := signedIdentity(domain.Identity{ID: 302, FirstName: "Борис"}, time.Now())
	call := func(method, path, body, header string, result any) {
		t.Helper()
		headers := []string{}
		if header != "" {
			headers = append(headers, header)
		}
		res := profileRequest(router, method, "/api/"+path, "application/json", body, headers...)
		if res.Code != http.StatusOK || json.Unmarshal(res.Body.Bytes(), result) != nil {
			t.Fatalf("%s %s: %d %s", method, path, res.Code, res.Body)
		}
	}
	user := func(method, path, body, header string) profileResponse {
		t.Helper()
		var result profileResponse
		call(method, path, body, header, &result)
		return result
	}
	if got := user("GET", "me", "", alice); got.Onboarded || got.OnboardingStep != "welcome" || !got.FromMisis || got.University != "" {
		t.Fatalf("new profile: %+v", got)
	}
	for range 2 {
		if got := user("PUT", "me/onboarding/step", `{"step":"interests"}`, alice); got.Onboarded || got.OnboardingStep != "interests" {
			t.Fatalf("step: %+v", got)
		}
	}
	bad := profileRequest(router, "PUT", "/api/me/onboarding", "application/json",
		`{"interests":["Неизвестный"],"fromMisis":false,"university":"МФТИ"}`, alice)
	requireAPIError(t, bad, 400, "INVALID_ARGUMENT")
	if got := user("GET", "me", "", aliceAgain); got.OnboardingStep != "interests" || !got.FromMisis || len(got.Interests) != 0 {
		t.Fatalf("invalid completion changed profile: %+v", got)
	}

	body := `{"interests":["Робототехника","Go","Go","Безопасность","Алгоритмы"],"fromMisis":false,"university":"  МФТИ  "}`
	wantInterests := []string{"Go", "Алгоритмы", "Безопасность", "Робототехника"}
	got := user("PUT", "me/onboarding", body, alice)
	if !got.Onboarded || got.OnboardingStep != "done" || got.FromMisis || got.University != "МФТИ" ||
		got.Role != "МФТИ · участник ITAM" || !slices.Equal(got.Interests, wantInterests) {
		t.Fatalf("completed profile: %+v", got)
	}
	var home homeResponse
	call("GET", "home", "", alice, &home)
	if !home.HasPreferences || len(home.Recommendations) == 0 || home.Recommendations[0].Reasons[0].Type != "interest" {
		t.Fatalf("home did not use saved interests: %+v", home)
	}
	if got := user("PUT", "me/onboarding", `{"interests":[],"fromMisis":false}`, bob); !got.Onboarded ||
		got.FromMisis || got.University != "" || got.Role != "Студент другого вуза · участник ITAM" || len(got.Interests) != 0 {
		t.Fatalf("skipped/other account: %+v", got)
	}

	for _, test := range []struct {
		id, header string
		want       bool
	}{
		{"go-meetup", "", false},
		{"go-meetup", alice, true},
		{"design", alice, false},
		{"expired", alice, false},
		{"go-deadline", alice, false},
		{"undated", alice, false},
	} {
		var detail activityDetailResponse
		call("GET", "activities/"+test.id, "", test.header, &detail)
		if detail.GuestPass != test.want {
			t.Fatalf("guestPass for %s = %v, want %v", test.id, detail.GuestPass, test.want)
		}
	}
	var guest, outside listingResponse
	call("GET", "catalog", "", "", &guest)
	call("GET", "catalog", "", alice, &outside)
	if !guest.FromMisis || outside.FromMisis || !reflect.DeepEqual(guest.Counts, outside.Counts) {
		t.Fatal("education did not remain a viewer-only catalog field")
	}

	if edited := user("PUT", "me/education", `{"fromMisis":true,"university":"МФТИ"}`, aliceAgain); !edited.FromMisis ||
		edited.University != "" || edited.OnboardingStep != "done" || !slices.Equal(edited.Interests, wantInterests) {
		t.Fatalf("editing education changed the onboarding state or interests: %+v", edited)
	}
	if got := user("PUT", "me/onboarding", body, alice); !got.FromMisis || got.University != "" || !slices.Equal(got.Interests, wantInterests) {
		t.Fatalf("retry overwrote profile edits: %+v", got)
	}
	if got := user("PUT", "me/onboarding/step", `{"step":"interests"}`, alice); !got.Onboarded || got.OnboardingStep != "done" {
		t.Fatalf("late step reopened completed onboarding: %+v", got)
	}
}

func TestProfileDatabaseErrors(t *testing.T) {
	for _, tc := range []struct {
		err    error
		status int
		code   string
	}{
		{service.ErrProfileUnavailable, 503, "UNAVAILABLE"},
		{errors.New("internal details"), 500, "INTERNAL"},
	} {
		res := httptest.NewRecorder()
		writeProfileResult(res, nil, tc.err)
		requireAPIError(t, res, tc.status, tc.code)
		if strings.Contains(res.Body.String(), tc.err.Error()) {
			t.Fatal("internal error details leaked")
		}
	}
}
