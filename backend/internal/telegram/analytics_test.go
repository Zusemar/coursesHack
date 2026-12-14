package telegram

import (
	"context"
	"encoding/json"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type fakeReport struct{}

func (fakeReport) Report(_ context.Context, from, until time.Time, demo bool) ([][]string, error) {
	row := make([]string, 39)
	row[0] = "Всего"
	row[7] = "42"
	return [][]string{row}, nil
}

func TestAnalyticsCommand(t *testing.T) {
	now := time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)
	sent, photos := 0, 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/getUpdates") {
			w.Write([]byte(`{"ok":true,"result":[{"update_id":7,"message":{"chat":{"type":"private","id":123},"from":{"id":123},"text":"/analytics"}}]}`))
			return
		}
		if strings.HasSuffix(r.URL.Path, "/sendPhoto") {
			if r.FormValue("chat_id") != "123" {
				t.Error("wrong photo recipient")
			}
			file, h, err := r.FormFile("photo")
			if err != nil {
				t.Error(err)
				return
			}
			defer file.Close()
			cfg, err := png.DecodeConfig(file)
			if err != nil || cfg.Width != 1080 || cfg.Height != 1520 || !strings.HasSuffix(h.Filename, ".png") {
				t.Error("invalid dashboard", err)
			}
			photos++
			if photos == 2 {
				w.Write([]byte(`{"ok":false,"error_code":400}`))
				return
			}
			w.Write([]byte(`{"ok":true}`))
			return
		}
		if sent == 0 && !strings.HasPrefix(r.FormValue("caption"), "Подробная статистика") {
			t.Error("expected short caption")
		}
		if sent == 1 && !strings.Contains(r.FormValue("caption"), "Новые профили · 42") {
			t.Error("missing fallback caption")
		}
		if !strings.HasSuffix(r.URL.Path, "/sendDocument") || r.FormValue("chat_id") != "123" {
			t.Error("wrong delivery")
		}
		file, h, err := r.FormFile("document")
		if err != nil {
			t.Error(err)
			return
		}
		defer file.Close()
		if sent == 1 {
			if h.Filename != "itam-demo-2026-11-15-2026-12-14.csv" || !strings.HasPrefix(r.FormValue("caption"), "ДЕМО") {
				t.Error("wrong demo report")
			}
		} else if h.Filename != "itam-2026-12-08-2026-12-14.csv" {
			t.Error(h.Filename)
		}
		sent++
		w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()
	b := NewBot(testToken, server.URL)
	batch, err := b.nextUpdates(context.Background(), 0)
	if err != nil || len(batch) != 1 || batch[0].ID != 7 {
		t.Fatal(err)
	}
	for _, test := range []struct {
		id    int64
		kind  string
		age   int64
		allow bool
	}{
		{123, "private", 0, true}, {123, "group", 0, true}, {456, "private", 0, true}, {123, "private", 0, false}, {123, "private", 601, true},
	} {
		u := batch[0]
		u.Message.Date = now.Unix() - test.age
		u.Message.Chat.Type = test.kind
		u.Message.Chat.ID = test.id
		if err := b.process(context.Background(), fakeReport{}, map[int64]bool{123: test.allow}, u, now); err != nil {
			t.Fatal(err)
		}
	}
	demo := batch[0]
	demo.Message.Date = now.Unix()
	demo.Message.Text = "/analytics demo 30"
	if err := b.process(context.Background(), fakeReport{}, map[int64]bool{123: true}, demo, now); err != nil {
		t.Fatal(err)
	}
	if sent != 2 || photos != 2 {
		t.Fatal(sent)
	}
	for _, args := range [][]string{{"0"}, {"367"}, {"oops"}, {"2026-12-02", "2026-12-01"}} {
		if _, err := commandWindow(args, now); err == nil {
			t.Error(args)
		}
	}
}

func TestAnalyticsHelp(t *testing.T) {
	now := time.Date(2026, 12, 14, 15, 0, 0, 0, time.UTC)
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			ID   int64 `json:"chat_id"`
			Text string
			Mode string `json:"parse_mode"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Error(err)
		}
		if !strings.HasSuffix(r.URL.Path, "/sendMessage") || payload.ID != 123 || payload.Mode != "HTML" {
			t.Error("wrong help recipient or format")
		}
		for _, s := range []string{"<code>/analytics</code>", "/analytics 2026-12-01 2026-12-14", "/analytics demo course backend-golang 7", "/analytics_help"} {
			if !strings.Contains(payload.Text, s) {
				t.Error("missing", s)
			}
		}
		calls++
		w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()
	b := NewBot(testToken, server.URL)
	var u update
	u.Message.Chat.Type = "private"
	u.Message.Chat.ID = 123
	u.Message.From.ID = 123
	u.Message.Date = now.Unix()
	for _, cmd := range []string{"/analytics help", "/analytics_help", "/analytics ?", "/analytics course", "/analytics 400", "/analytics courses", "/analytics demo course unknown"} {
		u.Message.Text = cmd
		if err := b.process(context.Background(), fakeReport{}, map[int64]bool{123: true}, u, now); err != nil {
			t.Fatal(err)
		}
	}
	u.Message.Text = "/analytics_help"
	if err := b.process(context.Background(), nil, nil, u, now); err != nil {
		t.Fatal(err)
	}
	u.Message.Chat.Type = "group"
	if err := b.process(context.Background(), nil, map[int64]bool{123: true}, u, now); err != nil {
		t.Fatal(err)
	}
	if calls != 7 {
		t.Fatal(calls)
	}
}
