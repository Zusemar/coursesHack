package sources

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const maxResponse = 2 << 20

type httpStatusError int

func (status httpStatusError) Error() string { return fmt.Sprintf("HTTP %d", status) }

type sourceHTTP struct {
	client   *http.Client
	interval time.Duration
	accept   string
	// A source fetches sequentially. The same client paces pages and retries.
	next time.Time
}

func (h *sourceHTTP) get(ctx context.Context, address string) ([]byte, error) {
	const attempts = 3
	var lastErr error
	for attempt := 0; attempt < attempts; attempt++ {
		if err := wait(ctx, time.Until(h.next)); err != nil {
			return nil, err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
		if err != nil {
			return nil, err
		}
		accept := h.accept
		if accept == "" {
			accept = "application/json"
		}
		req.Header.Set("Accept", accept)
		req.Header.Set("User-Agent", "ITAM.Courses event-parser/1.0")
		resp, err := h.client.Do(req)
		// Pace after receiving headers to allow a full second even if DNS or TLS delayed the request.
		h.next = time.Now().Add(h.interval)
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			lastErr = fmt.Errorf("HTTP request: %w", err)
		} else if resp.StatusCode == http.StatusOK {
			body, readErr := io.ReadAll(io.LimitReader(resp.Body, maxResponse+1))
			resp.Body.Close()
			if readErr != nil {
				lastErr = fmt.Errorf("read response: %w", readErr)
			} else if len(body) > maxResponse {
				return nil, fmt.Errorf("response exceeds %d bytes", maxResponse)
			} else {
				return body, nil
			}
		} else {
			resp.Body.Close()
			lastErr = httpStatusError(resp.StatusCode)
			if resp.StatusCode != http.StatusTooManyRequests && resp.StatusCode < 500 {
				return nil, lastErr
			}
			if delay := retryAfter(resp.Header.Get("Retry-After"), time.Now()); delay > 0 {
				if delay > 30*time.Second {
					return nil, fmt.Errorf("%w (Retry-After exceeds 30s)", lastErr)
				}
				h.delay(delay)
			}
		}
		h.delay(time.Duration(attempt+1) * 500 * time.Millisecond)
	}
	return nil, fmt.Errorf("after %d attempts: %w", attempts, lastErr)
}

func (h *sourceHTTP) delay(d time.Duration) {
	if next := time.Now().Add(d); next.After(h.next) {
		h.next = next
	}
}

func retryAfter(value string, now time.Time) time.Duration {
	value = strings.TrimSpace(value)
	if seconds, err := strconv.ParseUint(value, 10, 31); err == nil {
		return time.Duration(seconds) * time.Second
	}
	if at, err := http.ParseTime(value); err == nil {
		return at.Sub(now)
	}
	return 0
}

func wait(ctx context.Context, delay time.Duration) error {
	if err := ctx.Err(); err != nil || delay <= 0 {
		return err
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
