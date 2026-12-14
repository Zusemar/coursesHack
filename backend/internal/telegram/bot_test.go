package telegram

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Zusemar/coursesHack/backend/internal/service"
)

const testToken = "123456:test-token-not-real"

func TestBotSend(t *testing.T) {
	var got map[string]any
	reply := `{"ok":true,"result":{}}`
	status := http.StatusOK
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/bot"+testToken+"/sendMessage" || r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		got = nil
		_ = json.NewDecoder(r.Body).Decode(&got)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(reply))
	}))
	defer server.Close()
	bot := NewBot(testToken, server.URL+"/")

	if err := bot.Send(context.Background(), 42, "Напоминание", "https://t.me/bot/app?startapp=activity_go"); err != nil {
		t.Fatal(err)
	}
	if got["chat_id"] != float64(42) || got["text"] != "Напоминание" {
		t.Fatalf("payload %v", got)
	}
	button := got["reply_markup"].(map[string]any)["inline_keyboard"].([]any)[0].([]any)[0].(map[string]any)
	if button["url"] != "https://t.me/bot/app?startapp=activity_go" {
		t.Fatalf("button %v", button)
	}

	if err := bot.Send(context.Background(), 42, "Без кнопки", ""); err != nil || got["reply_markup"] != nil {
		t.Fatalf("message without a button: %v, %v", err, got["reply_markup"])
	}

	status, reply = http.StatusForbidden, `{"ok":false,"error_code":403,"description":"Forbidden: bot was blocked by the user"}`
	if err := bot.Send(context.Background(), 42, "x", ""); !errors.Is(err, service.ErrRecipientUnavailable) {
		t.Fatalf("403 must mean an unavailable recipient: %v", err)
	}
	status, reply = http.StatusBadRequest, `{"ok":false,"error_code":400,"description":"Bad Request: chat not found"}`
	if err := bot.Send(context.Background(), 42, "x", ""); !errors.Is(err, service.ErrRecipientUnavailable) {
		t.Fatalf("missing chat must mean an unavailable recipient: %v", err)
	}
	status, reply = http.StatusTooManyRequests, `{"ok":false,"error_code":429,"description":"Too Many Requests: retry after 5"}`
	err := bot.Send(context.Background(), 42, "x", "")
	if err == nil || errors.Is(err, service.ErrRecipientUnavailable) || strings.Contains(err.Error(), testToken) {
		t.Fatalf("429 must be a temporary error without the token: %v", err)
	}

	server.Close()
	err = bot.Send(context.Background(), 42, "x", "")
	if err == nil || strings.Contains(err.Error(), testToken) {
		t.Fatalf("network error must not reveal the token: %v", err)
	}
}

func TestSendDocument(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/bot"+testToken+"/sendDocument" || r.FormValue("chat_id") != "125" || r.FormValue("caption") != "Сводка" {
			t.Error("wrong recipient or route")
		}
		file, h, err := r.FormFile("document")
		if err != nil {
			t.Error(err)
			return
		}
		defer file.Close()
		raw, err := io.ReadAll(file)
		if err != nil || string(raw) != "тест;CSV" || h.Filename != "itam.csv" {
			t.Error("invalid document")
		}
		w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()
	if err := NewBot(testToken, server.URL).SendDocument(context.Background(), 125, "itam.csv", []byte("тест;CSV"), "Сводка"); err != nil {
		t.Fatal(err)
	}
}
