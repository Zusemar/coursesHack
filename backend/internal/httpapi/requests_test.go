package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
	"github.com/Zusemar/coursesHack/backend/internal/repository/postgres"
	"github.com/Zusemar/coursesHack/backend/internal/service"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	mentorRequestsPath   = "/api/mentor-requests"
	myMentorRequestsPath = "/api/me/mentor-requests"
	feedbackPath         = "/api/feedback"
	validGoal            = "Подготовиться к хакатону"
)

type fakeRequestStore struct {
	requests map[int64][]service.MentorRequest
	feedback []service.Feedback
	err      error
}

func (s *fakeRequestStore) CreateMentorRequest(_ context.Context, user domain.Identity, d domain.MentorRequestDraft) (service.MentorRequest, error) {
	if s.err != nil {
		return service.MentorRequest{}, s.err
	}
	r := service.MentorRequest{ID: fmt.Sprintf("mr-%d", len(s.requests[user.ID])), MentorID: d.MentorID, MentorName: d.MentorName,
		Goal: d.Goal, Details: d.Details, Status: domain.MentorRequestReview, CreatedAt: time.Now()}
	s.requests[user.ID] = append([]service.MentorRequest{r}, s.requests[user.ID]...)
	return r, nil
}

func (s *fakeRequestStore) MentorRequests(_ context.Context, userID int64) ([]service.MentorRequest, error) {
	return s.requests[userID], s.err
}

func (s *fakeRequestStore) CreateFeedback(_ context.Context, _ domain.Identity, d domain.FeedbackDraft) (service.Feedback, error) {
	if s.err != nil {
		return service.Feedback{}, s.err
	}
	f := service.Feedback{ID: "fb-1", Type: d.Type, Subject: d.Subject, Text: d.Text, CreatedAt: time.Now()}
	s.feedback = append(s.feedback, f)
	return f, nil
}

func TestMentorDirectoryLookup(t *testing.T) {
	directory := Mentors()
	if name, ok := directory.MentorName("danila-artamonov"); !ok || name != "Данила Артамонов" {
		t.Fatal(name, ok)
	}
	if _, ok := directory.MentorName("unknown"); ok {
		t.Fatal("unknown mentor resolved")
	}
	if len(directory.Goals()) == 0 {
		t.Fatal("program has no goals")
	}
}

func TestRequestsWithFakeStore(t *testing.T) {
	store := &fakeRequestStore{requests: map[int64][]service.MentorRequest{}}
	router := NewRouter(nil, nil, nil, nil, nil, testAuthenticator(testBotToken, ""),
		WithRequests(service.NewRequests(store, Mentors())))
	alice := signedIdentity(domain.Identity{ID: 1, FirstName: "Алиса"}, time.Now())
	bob := signedIdentity(domain.Identity{ID: 2, FirstName: "Борис"}, time.Now())
	post := func(path, body, user string) (int, string) {
		resp := profileRequest(router, "POST", path, "application/json", body, user)
		return resp.Code, resp.Body.String()
	}

	requireAPIError(t, profileRequest(router, "POST", mentorRequestsPath, "application/json", `{}`), 401, "AUTH_REQUIRED")
	requireAPIError(t, profileRequest(router, "GET", myMentorRequestsPath, "", ""), 401, "AUTH_REQUIRED")
	requireAPIError(t, profileRequest(router, "POST", feedbackPath, "application/json", `{}`), 401, "AUTH_REQUIRED")
	requireAPIError(t, profileRequest(router, "POST", mentorRequestsPath, "text/plain", "{}", alice), 415, "UNSUPPORTED_MEDIA_TYPE")
	requireAPIError(t, profileRequest(router, "GET", myMentorRequestsPath+"?userId=2", "", "", alice), 400, "INVALID_ARGUMENT")

	details := `"details":"Хочу разобрать проект перед хакатоном"`
	for body, want := range map[string]string{
		`null`: "Некорректное тело запроса",
		`[]`:   "Некорректное тело запроса",
		`{"goal":"x",` + details + `,"userId":2}`:                                    "Некорректное тело запроса",
		`{"goal":"` + validGoal + `",` + details + `} {}`:                            "Некорректное тело запроса",
		`{"goal":"Просто так",` + details + `}`:                                      "Выберите, с чем нужна помощь",
		`{"goal":"` + validGoal + `","details":"  мало  "}`:                          "Опишите запрос хотя бы парой предложений",
		`{"goal":"` + validGoal + `","details":"` + strings.Repeat("а", 2001) + `"}`: "Текст слишком длинный — сократите до 2000 символов",
	} {
		if code, got := post(mentorRequestsPath, body, alice); code != 400 || !strings.Contains(got, want) {
			t.Fatalf("%s: %d %s", body, code, got)
		}
	}
	requireAPIError(t, profileRequest(router, "POST", mentorRequestsPath, "application/json",
		`{"mentorId":"nobody","goal":"`+validGoal+`",`+details+`}`, alice), 404, "NOT_FOUND")

	code, body := post(mentorRequestsPath, `{"mentorId":"danila-artamonov","goal":"`+validGoal+`","details":"  Хочу разобрать проект перед хакатоном "}`, alice)
	var created mentorRequestResponse
	if code != 201 || json.Unmarshal([]byte(body), &created) != nil || created.MentorName == nil || *created.MentorName != "Данила Артамонов" ||
		created.Details != "Хочу разобрать проект перед хакатоном" || created.Status != "review" || created.StatusLabel != "У координатора" {
		t.Fatalf("create: %d %s", code, body)
	}
	if code, body := post(mentorRequestsPath, `{"mentorId":null,"goal":"`+validGoal+`",`+details+`}`, alice); code != 201 ||
		!strings.Contains(body, `"mentorId":null`) || !strings.Contains(body, `"mentorName":null`) {
		t.Fatalf("match request: %d %s", code, body)
	}

	list := func(user string) []mentorRequestResponse {
		t.Helper()
		resp := profileRequest(router, "GET", myMentorRequestsPath, "", "", user)
		var result []mentorRequestResponse
		if resp.Code != 200 || json.Unmarshal(resp.Body.Bytes(), &result) != nil || result == nil {
			t.Fatalf("list: %d %s", resp.Code, resp.Body)
		}
		return result
	}
	if mine := list(alice); len(mine) != 2 || mine[0].MentorID != nil || *mine[1].MentorID != "danila-artamonov" {
		t.Fatalf("alice: %+v", mine)
	}
	if other := list(bob); len(other) != 0 {
		t.Fatalf("bob: %+v", other)
	}

	for body, want := range map[string]string{
		`{"type":"praise","text":"Всё отлично"}`: "Выберите тип обращения",
		`{"type":"bug","text":"  ой "}`:          "Напишите пару слов",
		`{"type":"idea","text":"Добавьте тёмную тему","subject":"` + strings.Repeat("т", 301) + `"}`: "Тема слишком длинная",
		`{"type":"idea","text":"Добавьте тёмную тему","rating":5}`:                                   "Некорректное тело запроса",
	} {
		if code, got := post(feedbackPath, body, alice); code != 400 || !strings.Contains(got, want) {
			t.Fatalf("%s: %d %s", body, code, got)
		}
	}
	code, body = post(feedbackPath, `{"type":"appeal","subject":"Go: урок 3","text":" Я был на занятии "}`, alice)
	var fb feedbackResponse
	if code != 201 || json.Unmarshal([]byte(body), &fb) != nil || fb.Type != "appeal" || fb.Subject == nil || *fb.Subject != "Go: урок 3" || fb.Text != "Я был на занятии" {
		t.Fatalf("feedback: %d %s", code, body)
	}
	if code, body := post(feedbackPath, `{"type":"idea","subject":"  ","text":"Добавьте тёмную тему"}`, alice); code != 201 || !strings.Contains(body, `"subject":null`) {
		t.Fatalf("blank subject: %d %s", code, body)
	}

	store.err = errors.Join(service.ErrRequestsUnavailable, errors.New("db down"))
	requireAPIError(t, profileRequest(router, "GET", myMentorRequestsPath, "", "", alice), 503, "UNAVAILABLE")
	requireAPIError(t, profileRequest(router, "POST", feedbackPath, "application/json", `{"type":"bug","text":"Не грузится"}`, alice), 503, "UNAVAILABLE")
}

func TestPostgresRequests(t *testing.T) {
	cfg := postgresTestConfig(t, "CATALOG_TEST_DATABASE_URL", "requests_test")
	ctx := context.Background()
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	router := NewRouter(pool.Ping, nil, nil, nil, nil, testAuthenticator(testBotToken, ""),
		WithRequests(service.NewRequests(postgres.NewRequestRepository(pool), Mentors())))
	alice := signedIdentity(domain.Identity{ID: 5001, FirstName: "Алиса"}, time.Now())
	bob := signedIdentity(domain.Identity{ID: 5002, FirstName: "Борис"}, time.Now())
	post := func(path, body, user string) []byte {
		t.Helper()
		resp := profileRequest(router, "POST", path, "application/json", body, user)
		if resp.Code != 201 {
			t.Fatalf("%s: %d %s", path, resp.Code, resp.Body)
		}
		return resp.Body.Bytes()
	}
	post(mentorRequestsPath, `{"mentorId":"arseniy-koveshnikov","goal":"Подготовиться к собеседованию","details":"Посмотрите моё портфолио, пожалуйста"}`, alice)
	post(mentorRequestsPath, `{"mentorId":null,"goal":"`+validGoal+`","details":"Ищу ментора для команды на хакатон"}`, alice)
	post(feedbackPath, `{"type":"appeal","subject":"Go: урок 3","text":"Я был на занятии, но отметки нет"}`, bob)

	resp := profileRequest(router, "GET", myMentorRequestsPath, "", "", alice)
	var mine []mentorRequestResponse
	if resp.Code != 200 || json.Unmarshal(resp.Body.Bytes(), &mine) != nil || len(mine) != 2 ||
		mine[0].MentorID != nil || mine[0].Goal != validGoal ||
		mine[1].MentorName == nil || *mine[1].MentorName != "Арсений Ковешников" || mine[1].StatusLabel != "У координатора" || mine[1].ID == "" {
		t.Fatalf("alice requests: %d %s", resp.Code, resp.Body)
	}
	if resp := profileRequest(router, "GET", myMentorRequestsPath, "", "", bob); resp.Code != 200 || strings.TrimSpace(resp.Body.String()) != "[]" {
		t.Fatalf("bob requests: %d %s", resp.Code, resp.Body)
	}
	var stored struct {
		users, feedback int
		subject         string
	}
	if err := pool.QueryRow(ctx, `
		SELECT (SELECT count(*) FROM users WHERE telegram_id IN (5001, 5002)),
		       (SELECT count(*) FROM feedback WHERE user_id = 5002 AND type = 'appeal'),
		       (SELECT subject FROM feedback WHERE user_id = 5002)
	`).Scan(&stored.users, &stored.feedback, &stored.subject); err != nil {
		t.Fatal(err)
	}
	if stored.users != 2 || stored.feedback != 1 || stored.subject != "Go: урок 3" {
		t.Fatalf("stored: %+v", stored)
	}
}
