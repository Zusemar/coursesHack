package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
	"github.com/Zusemar/coursesHack/backend/migrations"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

func TestPostgresEducation(t *testing.T) {
	cfg := postgresTestSchema(t, "PROFILE_TEST_DATABASE_URL", "education_test")
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	// Exercise the upgrade with a real version 7 profile and its saved interests.
	db := stdlib.OpenDB(*cfg.ConnConfig)
	defer db.Close()
	provider, err := goose.NewProvider(goose.DialectPostgres, db, os.DirFS("../../migrations"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.UpTo(ctx, 7); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `
  INSERT INTO users (telegram_id, first_name, last_name, onboarding_step, from_misis, university, telegram_auth_date)
  VALUES (399, 'Прежний', '', 'done', false, 'МФТИ', now());
  INSERT INTO user_interests (user_id, interest_id) VALUES (399, 'go');
 `); err != nil {
		t.Fatal(err)
	}
	if err := migrations.Up(ctx, cfg.ConnConfig); err != nil {
		t.Fatal(err)
	}

	openRouter := func() (http.Handler, *pgxpool.Pool) {
		t.Helper()
		pool, err := pgxpool.NewWithConfig(ctx, cfg)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(pool.Close)
		return newTestRouter(pool, testAuthenticator(testBotToken, "")), pool
	}
	router, pool := openRouter()
	login := func(id int64) string {
		return signedIdentity(domain.Identity{ID: id, FirstName: "Студент"}, time.Now())
	}
	alice, bob, legacy, third := login(301), login(302), login(399), login(303)
	call := func(method, path, body, header string, dst any) {
		t.Helper()
		var headers []string
		if header != "" {
			headers = append(headers, header)
		}
		res := profileRequest(router, method, "/api/"+path, "application/json", body, headers...)
		if res.Code != 200 || json.Unmarshal(res.Body.Bytes(), dst) != nil {
			t.Fatalf("%s %s: %d %s", method, path, res.Code, res.Body)
		}
	}
	user := func(method, path, body, header string) profileResponse {
		t.Helper()
		var result profileResponse
		call(method, path, body, header, &result)
		return result
	}
	var institutes []instituteResponse
	call("GET", "institutes", "", "", &institutes)
	want := []instituteResponse{
		{"ikn", "ИКН", "Институт компьютерных наук"},
		{"inm", "ИНМ", "Институт новых материалов"},
		{"it", "ИТ", "Институт технологий"},
		{"ieu", "ИЭУ", "Институт экономики и управления"},
		{"gi", "ГИ", "Горный институт"},
		{"ibo", "ИБО", "Институт базового образования"},
	}
	if !slices.Equal(institutes, want) {
		t.Fatalf("institutes = %+v, want %+v", institutes, want)
	}
	if data := user("GET", "me", "", legacy); !data.Onboarded || data.FromMisis || data.University != "МФТИ" ||
		data.Institute != nil || data.Group != "" || !slices.Equal(data.Interests, []string{"Go"}) {
		t.Fatalf("legacy profile after migration: %+v", data)
	}

	putError := func(path, body string) {
		t.Helper()
		res := profileRequest(router, "PUT", "/api/me/"+path, "application/json", body, alice)
		requireAPIError(t, res, 400, "INVALID_ARGUMENT")
	}
	putError("onboarding/step", `{"step":"interests","interests":["Неизвестный"]}`)
	if data := user("GET", "me", "", alice); data.OnboardingStep != "welcome" || len(data.Interests) > 0 {
		t.Fatalf("invalid advance changed profile: %+v", data)
	}
	step := `{"step":"interests","interests":["Go","Figma","Go"]}`
	for range 2 {
		if data := user("PUT", "me/onboarding/step", step, alice); data.OnboardingStep != "interests" ||
			!slices.Equal(data.Interests, []string{"Figma", "Go"}) {
			t.Fatalf("advance: %+v", data)
		}
	}
	pool.Close()
	router, pool = openRouter()
	if data := user("GET", "me", "", login(301)); data.OnboardingStep != "interests" ||
		!slices.Equal(data.Interests, []string{"Figma", "Go"}) {
		t.Fatalf("resumed profile: %+v", data)
	}
	putError("onboarding", `{"interests":["Go"],"fromMisis":true,"institute":"other","group":"БИВТ-25-15"}`)
	putError("onboarding", `{"interests":["Go"],"fromMisis":true,"institute":"ikn","group":"БИВТ-2515"}`)
	if data := user("GET", "me", "", alice); data.Onboarded || data.Institute != nil ||
		!slices.Equal(data.Interests, []string{"Figma", "Go"}) {
		t.Fatalf("invalid completion changed profile: %+v", data)
	}

	complete := `{"interests":["Go","Figma"],"fromMisis":true,"institute":"ikn","group":" бивт — 25_15 "}`
	if data := user("PUT", "me/onboarding", complete, alice); !data.Onboarded || !data.FromMisis ||
		data.Institute == nil || *data.Institute != want[0] || data.Group != "БИВТ-25-15" {
		t.Fatalf("completed profile: %+v", data)
	}
	pool.Close()
	router, pool = openRouter()
	if data := user("GET", "me", "", alice); !data.Onboarded ||
		data.Institute == nil || *data.Institute != want[0] || data.Group != "БИВТ-25-15" {
		t.Fatalf("study data after restart: %+v", data)
	}
	if data := user("GET", "me", "", bob); data.Onboarded || data.Institute != nil || data.Group != "" || len(data.Interests) > 0 {
		t.Fatalf("other account: %+v", data)
	}
	for range 2 {
		if data := user("PUT", "me/onboarding", `{"skip":true}`, bob); !data.Onboarded || len(data.Interests) > 0 {
			t.Fatalf("skip from first step: %+v", data)
		}
	}
	user("PUT", "me/onboarding/step", step, third)
	if data := user("PUT", "me/onboarding", `{"skip":true}`, third); !data.Onboarded || data.Institute != nil ||
		!slices.Equal(data.Interests, []string{"Figma", "Go"}) {
		t.Fatalf("skip from second step: %+v", data)
	}

	putError("education", `{"fromMisis":true,"institute":"other"}`)
	if data := user("PUT", "me/education", `{"fromMisis":true,"institute":"gi"}`, alice); data.Institute == nil ||
		*data.Institute != want[4] || data.Group != "БИВТ-25-15" {
		t.Fatalf("edit and retain omitted group: %+v", data)
	}
	if data := user("PUT", "me/education", `{"fromMisis":true,"institute":"","group":""}`, alice); data.Institute != nil || data.Group != "" {
		t.Fatalf("clear academic fields: %+v", data)
	}
	if data := user("PUT", "me/education", `{"fromMisis":true,"institute":"gi","group":"бпм 23 рк 1"}`, alice); data.Group != "БПМ-23-РК-1" {
		t.Fatalf("edit group with letters: %+v", data)
	}
	if data := user("PUT", "me/education", `{"fromMisis":false,"university":" МФТИ "}`, alice); data.FromMisis ||
		data.University != "МФТИ" || data.Institute != nil || data.Group != "" || !data.Onboarded {
		t.Fatalf("external education: %+v", data)
	}
	pool.Close()
	router, _ = openRouter()
	for _, data := range []profileResponse{
		user("GET", "me", "", alice),
		user("PUT", "me/onboarding", complete, alice),
		user("PUT", "me/onboarding/step", `{"step":"interests","interests":[]}`, alice),
	} {
		if data.University != "МФТИ" || data.FromMisis || !data.Onboarded || !slices.Equal(data.Interests, []string{"Figma", "Go"}) {
			t.Fatalf("restart or late retry changed profile: %+v", data)
		}
	}
}
