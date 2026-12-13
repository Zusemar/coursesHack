package httpapi

import (
	"context"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
	"github.com/Zusemar/coursesHack/backend/internal/repository/postgres"
	"github.com/Zusemar/coursesHack/backend/internal/service"
	"github.com/jackc/pgx/v5/pgxpool"
)

const creditsPath = "/api/me/credit-applications"

type fakeCredits struct{ saves int }

func (f *fakeCredits) Options(context.Context, int64) (service.CreditOptions, error) {
	return service.CreditOptions{Types: []service.CreditType{{ID: "prize", Title: "Победа"}}}, nil
}

func (f *fakeCredits) List(context.Context, int64) ([]service.CreditApplication, error) {
	return nil, nil
}

func (f *fakeCredits) Get(context.Context, int64, string) (service.CreditApplication, error) {
	return service.CreditApplication{}, domain.ErrResourceNotFound
}

func (f *fakeCredits) Save(context.Context, int64, string, service.CreditDraft) (service.CreditApplication, error) {
	f.saves++
	return service.CreditApplication{}, service.ErrCreditsUnavailable
}

func TestCreditsRequestValidation(t *testing.T) {
	fake := &fakeCredits{}
	router := NewRouter(nil, nil, nil, nil, nil, testAuthenticator(testBotToken, ""), WithCredits(fake))
	header := signedIdentity(domain.Identity{ID: 1, FirstName: "Тест"}, time.Now())
	requireAPIError(t, profileRequest(router, "GET", "/api/credits/options", "", ""), 401, "AUTH_REQUIRED")
	requireAPIError(t, profileRequest(router, "GET", creditsPath, "", ""), 401, "AUTH_REQUIRED")
	requireAPIError(t, profileRequest(router, "POST", creditsPath, "application/json", `{}`), 401, "AUTH_REQUIRED")

	options := requireJSON[creditOptionsResponse](t, profileRequest(router, "GET", "/api/credits/options", "", "", header), 200)
	if len(options.Types) != 1 || options.FromVisits == nil || options.Rules == nil || options.Statuses["review"] != "На рассмотрении" {
		t.Fatalf("options: %+v", options)
	}
	if list := requireJSON[[]creditApplicationResponse](t, profileRequest(router, "GET", creditsPath, "", "", header), 200); list == nil {
		t.Fatal("list must be an empty array")
	}
	requireAPIError(t, profileRequest(router, "GET", creditsPath+"?userId=2", "", "", header), 400, "INVALID_ARGUMENT")
	requireAPIError(t, profileRequest(router, "GET", creditsPath+"/cr-autumn-hack", "", "", header), 404, "NOT_FOUND")
	requireAPIError(t, profileRequest(router, "GET", creditsPath+"/00000000-0000-0000-0000-000000000000", "", "", header), 404, "NOT_FOUND")
	requireAPIError(t, profileRequest(router, "POST", creditsPath, "text/plain", `{}`, header), 415, "UNSUPPORTED_MEDIA_TYPE")
	for _, body := range []string{`{"userId":2}`, `{"proofs":"a.pdf"}`, `{"submit":"yes"}`, `{} {}`, `[`} {
		requireAPIError(t, profileRequest(router, "POST", creditsPath, "application/json", body, header), 400, "INVALID_ARGUMENT")
	}
	requireAPIError(t, profileRequest(router, "PUT", creditsPath+"/BAD", "application/json", `{}`, header), 404, "NOT_FOUND")
	if fake.saves != 0 {
		t.Fatal("invalid requests reached the service")
	}
	requireAPIError(t, profileRequest(router, "POST", creditsPath, "application/json", `{"competition":"ICPC"}`, header), 503, "UNAVAILABLE")
}

func TestPostgresCredits(t *testing.T) {
	ctx := context.Background()
	pool, err := pgxpool.NewWithConfig(ctx, postgresTestConfig(t, "CATALOG_TEST_DATABASE_URL", "credits_test"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if _, err := pool.Exec(ctx, registrationFixture+`
 INSERT INTO users (telegram_id, first_name, onboarding_step, from_misis, university, telegram_auth_date) VALUES
  (1001, 'Alice', 'done', true, '', now()), (1002, 'Bob', 'done', false, 'МФТИ', now());
 INSERT INTO activities (id, title, kind, description, eyebrow, series, poster_number, art, color, organizer, published_at)
 VALUES ('spring-hack', 'Весенний хакатон ITAM', 'hackathon', '', '', '', '01', 'arc', 'mint', 'ITAM', now());
 INSERT INTO activity_sessions (id, activity_id, starts_at, ends_at) VALUES ('spring-hack-day', 'spring-hack', now() - interval '2 days', now() - interval '1 day');
 INSERT INTO checkin_codes (id, session_id, code_hash, valid_from, expires_at)
 VALUES ('11111111-1111-1111-1111-111111111111', 'spring-hack-day', decode(repeat('ab', 32), 'hex'), now() - interval '2 days', now() - interval '1 day');
 INSERT INTO attendances (user_id, session_id, checkin_code_id) VALUES (1001, 'spring-hack-day', '11111111-1111-1111-1111-111111111111');`); err != nil {
		t.Fatal(err)
	}
	zone, _ := time.LoadLocation("Europe/Moscow")
	router := NewRouter(pool.Ping, nil, nil, nil, nil, testAuthenticator(testBotToken, ""),
		WithCredits(service.NewCredits(postgres.NewCreditRepository(pool), zone)))
	alice := signedIdentity(domain.Identity{ID: 1001, FirstName: "Alice"}, time.Now())
	bob := signedIdentity(domain.Identity{ID: 1002, FirstName: "Bob"}, time.Now())
	carol := signedIdentity(domain.Identity{ID: 1003, FirstName: "Carol"}, time.Now())
	send := func(method, path, body, user string) *httptest.ResponseRecorder {
		return profileRequest(router, method, path, "application/json", body, user)
	}

	options := requireJSON[creditOptionsResponse](t, profileRequest(router, "GET", "/api/credits/options", "", "", alice), 200)
	if len(options.Types) != 2 || options.Types[0].ID != "prize" || len(options.Rules) != 4 ||
		len(options.FromVisits) != 1 || options.FromVisits[0] != "Весенний хакатон ITAM" ||
		options.Competitions[0] != "Весенний хакатон ITAM" || len(options.Competitions) != 5 {
		t.Fatalf("options: %+v", options)
	}
	if bobOptions := requireJSON[creditOptionsResponse](t, profileRequest(router, "GET", "/api/credits/options", "", "", bob), 200); len(bobOptions.FromVisits) != 0 {
		t.Fatalf("bob options: %+v", bobOptions)
	}

	requireAPIError(t, send("POST", creditsPath, `{"competition":"ICPC"}`, bob), 403, "NOT_MISIS")
	requireAPIError(t, send("POST", creditsPath, `{"competition":"ICPC"}`, carol), 403, "NOT_MISIS")
	requireAPIError(t, send("POST", creditsPath, `{"type":"unknown"}`, alice), 400, "INVALID_ARGUMENT")
	requireAPIError(t, send("POST", creditsPath, `{"type":"prize","competition":"ICPC","submit":true}`, alice), 422, "INVALID")

	draft := requireJSON[creditApplicationResponse](t, send("POST", creditsPath, `{"type":"prize","competition":" Весенний хакатон ITAM ","result":"","proofs":[]}`, alice), 201)
	if draft.Status != "draft" || draft.StatusLabel != "Черновик" || draft.Competition != "Весенний хакатон ITAM" ||
		draft.Proofs == nil || draft.SubmittedAt != nil || draft.Semester != service.Semester(time.Now().In(zone)) {
		t.Fatalf("draft: %+v", draft)
	}
	path := creditsPath + "/" + draft.ID
	requireAPIError(t, profileRequest(router, "GET", path, "", "", bob), 404, "NOT_FOUND")
	requireAPIError(t, send("PUT", path, `{"competition":"x"}`, bob), 403, "NOT_MISIS")
	if got := requireJSON[creditApplicationResponse](t, profileRequest(router, "GET", path, "", "", alice), 200); got.ID != draft.ID {
		t.Fatalf("get: %+v", got)
	}

	submitted := requireJSON[creditApplicationResponse](t, send("PUT", path,
		`{"type":"prize","competition":"Весенний хакатон ITAM","result":"2 место","contribution":"Бэкенд","proofs":["diploma.pdf","https://itam.example/results"],"submit":true}`, alice), 200)
	if submitted.Status != "review" || submitted.StatusLabel != "На рассмотрении" || submitted.SubmittedAt == nil ||
		submitted.Comment == "" || len(submitted.Proofs) != 2 || !submitted.CreatedAt.Equal(draft.CreatedAt) {
		t.Fatalf("submitted: %+v", submitted)
	}
	requireAPIError(t, send("PUT", path, `{"competition":"x"}`, alice), 409, "LOCKED")

	// The commission asks for changes; the student may edit again.
	if _, err := pool.Exec(ctx, "UPDATE credit_applications SET status='changes', comment='Нужен диплом' WHERE id=$1", draft.ID); err != nil {
		t.Fatal(err)
	}
	if again := requireJSON[creditApplicationResponse](t, send("PUT", path, `{"type":"sport-programming","competition":"ICPC"}`, alice), 200); again.Status != "draft" || again.Comment != "" {
		t.Fatalf("again: %+v", again)
	}
	second := requireJSON[creditApplicationResponse](t, send("POST", creditsPath, `{}`, alice), 201)
	list := requireJSON[[]creditApplicationResponse](t, profileRequest(router, "GET", creditsPath, "", "", alice), 200)
	if len(list) != 2 || list[0].ID != second.ID || second.Type != nil {
		t.Fatalf("list: %+v", list)
	}
	if bobList := requireJSON[[]creditApplicationResponse](t, profileRequest(router, "GET", creditsPath, "", "", bob), 200); len(bobList) != 0 {
		t.Fatalf("bob list: %+v", bobList)
	}
}
