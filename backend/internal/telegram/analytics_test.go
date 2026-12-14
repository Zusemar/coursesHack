package telegram

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type fakeReport struct{}

func (fakeReport) Report(_ context.Context, from, until time.Time) ([][]string, error) {
	row := make([]string, 24)
	row[0] = "Всего"
	row[7] = "42"
	return [][]string{row}, nil
}

func TestAnalyticsCommand(t *testing.T) {
	now := time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)
	sent := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/getUpdates") {
			w.Write([]byte(`{"ok":true,"result":[{"update_id":7,"message":{"chat":{"type":"private","id":123},"from":{"id":123},"text":"/analytics"}}]}`))
			return
		}
		if !strings.HasSuffix(r.URL.Path, "/sendDocument") || r.FormValue("chat_id") != "123" || !strings.Contains(r.FormValue("caption"), "Новые профили · 42") {
			t.Error("wrong delivery")
		}
		file, h, err := r.FormFile("document")
		if err != nil {
			t.Error(err)
			return
		}
		defer file.Close()
		if h.Filename != "itam-2026-12-08-2026-12-14.csv" {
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
	if sent != 1 {
		t.Fatal(sent)
	}
	for _, args := range [][]string{{"0"}, {"367"}, {"oops"}, {"2026-12-02", "2026-12-01"}} {
		if _, err := commandWindow(args, now); err == nil {
			t.Error(args)
		}
	}
}
