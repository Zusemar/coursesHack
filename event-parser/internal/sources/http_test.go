package sources

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestSourceHTTPRetries(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch requests.Add(1) {
		case 1:
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
		case 2:
			w.WriteHeader(http.StatusBadGateway)
		case 3:
			fmt.Fprint(w, "ok")
		default:
			t.Error("unexpected request")
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer server.Close()
	client := sourceHTTP{client: server.Client()}
	body, err := client.get(context.Background(), server.URL)
	if err != nil || string(body) != "ok" || requests.Load() != 3 {
		t.Fatalf("got %q, %v, %d requests", body, err, requests.Load())
	}
}

func TestSourceHTTPErrors(t *testing.T) {
	for _, tc := range []struct {
		name, message string
		handler       http.HandlerFunc
	}{
		{"forbidden", "HTTP 403", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusForbidden) }},
		{"server error", "after 3 attempts", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusServiceUnavailable) }},
		{"retry after", "Retry-After exceeds 30s", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Retry-After", "120")
			w.WriteHeader(http.StatusTooManyRequests)
		}},
		{"oversize", "response exceeds", func(w http.ResponseWriter, _ *http.Request) {
			fmt.Fprint(w, strings.Repeat("x", maxResponse+1))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(tc.handler)
			defer server.Close()
			client := sourceHTTP{client: server.Client()}
			_, err := client.get(context.Background(), server.URL)
			if err == nil || !strings.Contains(err.Error(), tc.message) {
				t.Fatalf("got %v, want %q", err, tc.message)
			}
		})
	}
}

func TestSourceHTTPNetworkAndCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	server.Close()
	client := sourceHTTP{client: server.Client()}
	if _, err := client.get(context.Background(), server.URL); err == nil || !strings.Contains(err.Error(), "HTTP request") {
		t.Fatalf("got %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	started := make(chan struct{})
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-r.Context().Done()
	}))
	defer server.Close()
	client = sourceHTTP{client: server.Client()}
	done := make(chan error, 1)
	go func() {
		_, err := client.get(ctx, server.URL)
		done <- err
	}()
	<-started
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want context cancellation", err)
	}
}

func TestRetryAfter(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	if got := retryAfter(now.Add(2*time.Second).Format(http.TimeFormat), now); got != 2*time.Second {
		t.Fatalf("HTTP date: %v", got)
	}
	if got := retryAfter("5", now); got != 5*time.Second {
		t.Fatalf("seconds: %v", got)
	}
}
