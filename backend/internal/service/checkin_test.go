package service

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"
)

func TestCheckinLimitAndKey(t *testing.T) {
	s := NewCheckins(nil, "test")
	now := time.Now()
	for range 10 {
		if !s.allow(1, now) {
			t.Fatal("early limit")
		}
	}
	if s.allow(1, now) || !s.allow(2, now) || !s.allow(2, now.Add(time.Minute)) || len(s.users) != 1 {
		t.Fatal("limit not isolated or expired")
	}
	hash := s.hash("one", "001234")
	if len(hash) != 32 || bytes.Equal(hash, s.hash("two", "001234")) || bytes.Equal(hash, NewCheckins(nil, "other").hash("one", "001234")) {
		t.Fatal("incorrect HMAC scope")
	}
	if _, _, err := NewCheckins(nil, "").Issue(context.Background(), "one", time.Minute); !errors.Is(err, ErrCheckinDisabled) {
		t.Fatal(err)
	}
	if _, _, err := s.Issue(context.Background(), "one", 0); err == nil {
		t.Fatal("accepted zero TTL")
	}
}
