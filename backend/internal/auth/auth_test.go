package auth

import (
	"errors"
	"strings"
	"testing"
	"time"
)

// Fixture generated independently, including the signature field in the bot-token HMAC.
const telegramData = "auth_date=1797000000&query_id=Q%2B1&signature=opaque-sig&user=%7B%22id%22%3A4294967297%2C%22first_name%22%3A%22%D0%90%D0%BB%D1%91%D0%BD%D0%B0+%2B+%D0%81%22%2C%22last_name%22%3A%22%D0%98%D0%B2%D0%B0%D0%BD%D0%BE%D0%B2%D0%B0%22%7D&hash=1d3b2a256aef2d1642952292e1e84ffc004f94592368e2e4f57041e5a2bb18dd"

func TestTelegramVerifier(t *testing.T) {
	const signed = "tma " + telegramData
	start := time.Unix(1797000000, 0)
	for _, tc := range []struct {
		name, token, header string
		offset              time.Duration
		wantErr             error
	}{
		{"valid", "fixture-token", signed, 0, nil},
		{"expiry boundary", "fixture-token", signed, 24 * time.Hour, nil},
		{"expired", "fixture-token", signed, 24*time.Hour + time.Second, ErrExpired},
		{"future boundary", "fixture-token", signed, -time.Minute, nil},
		{"future", "fixture-token", signed, -time.Minute - time.Second, ErrInvalid},
		{"wrong bot", "different-token", signed, 0, ErrInvalid},
		{"no bot configured", "", signed, 0, ErrInvalid},
		{"modified user", "fixture-token", strings.Replace(signed, "4294967297", "4294967298", 1), 0, ErrInvalid},
		{"modified auth date", "fixture-token", strings.Replace(signed, "1797000000", "1797000001", 1), 0, ErrInvalid},
		{"ambiguous auth date", "fixture-token", signed + "&auth_date=1797000000", 0, ErrInvalid},
		{"missing hash", "fixture-token", strings.Split(signed, "&hash=")[0], 0, ErrInvalid},
		{"ambiguous hash", "fixture-token", signed + "&hash=00", 0, ErrInvalid},
		{"malformed query", "fixture-token", signed + "&extra=%zz", 0, ErrInvalid},
		{"unsigned ID", "fixture-token", "tma user_id=4294967297", 0, ErrInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := NewVerifier(tc.token, "").Verify(tc.header, start.Add(tc.offset))
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("error = %v, want %v", err, tc.wantErr)
			}
			if err == nil && (got.ID != 4294967297 || got.FirstName != "Алёна + Ё" ||
				got.LastName != "Иванова" || !got.AuthDate.Equal(start)) {
				t.Fatalf("unexpected identity: %+v", got)
			}
		})
	}
}

func TestDevVerifier(t *testing.T) {
	secret := strings.Repeat("a", 32)
	for _, tc := range []struct {
		secret, header string
		wantErr        error
	}{
		{secret, "dev " + secret, nil},
		{secret, "dev " + secret + " 123", ErrInvalid},
		{secret, "dev wrong", ErrInvalid},
		{"", "dev " + secret, ErrInvalid},
		{secret, "tma " + secret, ErrInvalid},
	} {
		got, err := NewVerifier("", tc.secret).Verify(tc.header, time.Now())
		if !errors.Is(err, tc.wantErr) || (err == nil && got.ID != devUserID) {
			t.Errorf("identity = %+v, error = %v, want error %v", got, err, tc.wantErr)
		}
	}
}
