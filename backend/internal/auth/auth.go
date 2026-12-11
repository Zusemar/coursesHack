package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	maxAge          = 24 * time.Hour
	futureSkew      = time.Minute
	maxInitDataSize = 16 << 10

	// Telegram IDs have at most 52 significant bits.
	devUserID int64 = 1 << 52
)

var (
	ErrInvalid = errors.New("invalid authorization")
	ErrExpired = errors.New("expired authorization")
)

type Identity struct {
	ID        int64     `json:"id"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	AuthDate  time.Time `json:"-"`
}

type Verifier struct {
	telegramKey  []byte
	devTokenHash []byte
}

func NewVerifier(botToken, devToken string) Verifier {
	var v Verifier
	if botToken != "" {
		key := hmac.New(sha256.New, []byte("WebAppData"))
		key.Write([]byte(botToken))
		v.telegramKey = key.Sum(nil)
	}
	if devToken != "" {
		hash := sha256.Sum256([]byte(devToken))
		v.devTokenHash = hash[:]
	}
	return v
}

func (v Verifier) Verify(header string, now time.Time) (Identity, error) {
	scheme, data, ok := strings.Cut(header, " ")
	if !ok || data == "" || len(data) > maxInitDataSize {
		return Identity{}, ErrInvalid
	}
	switch {
	case strings.EqualFold(scheme, "tma") && len(v.telegramKey) != 0:
		return v.verifyTelegram(data, now)
	case strings.EqualFold(scheme, "dev") && len(v.devTokenHash) != 0:
		hash := sha256.Sum256([]byte(data))
		if hmac.Equal(hash[:], v.devTokenHash) {
			return Identity{ID: devUserID, FirstName: "Локальный", LastName: "профиль", AuthDate: now.UTC().Truncate(time.Second)}, nil
		}
	}
	return Identity{}, ErrInvalid
}

func (v Verifier) verifyTelegram(data string, now time.Time) (Identity, error) {
	fields, err := url.ParseQuery(data)
	if err != nil {
		return Identity{}, ErrInvalid
	}
	hash, err := hex.DecodeString(fields.Get("hash"))
	if err != nil || len(hash) != sha256.Size {
		return Identity{}, ErrInvalid
	}

	keys := make([]string, 0, len(fields))
	for key, values := range fields {
		// A field must encode exactly one line of the signed string.
		if len(values) != 1 || key == "" || strings.ContainsAny(key, "=\r\n") || strings.ContainsAny(values[0], "\r\n") {
			return Identity{}, ErrInvalid
		}
		if key != "hash" {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	lines := make([]string, 0, len(keys))
	for _, key := range keys {
		lines = append(lines, key+"="+fields.Get(key))
	}
	mac := hmac.New(sha256.New, v.telegramKey)
	mac.Write([]byte(strings.Join(lines, "\n")))
	if !hmac.Equal(hash, mac.Sum(nil)) {
		return Identity{}, ErrInvalid
	}

	seconds, err := strconv.ParseInt(fields.Get("auth_date"), 10, 64)
	if err != nil || seconds <= 0 || seconds > now.Add(futureSkew).Unix() {
		return Identity{}, ErrInvalid
	}
	var user Identity
	rawUser := fields.Get("user")
	if !utf8.ValidString(rawUser) || json.Unmarshal([]byte(rawUser), &user) != nil ||
		user.ID <= 0 || user.ID >= devUserID || strings.TrimSpace(user.FirstName) == "" ||
		strings.ContainsRune(user.FirstName, 0) || strings.ContainsRune(user.LastName, 0) {
		return Identity{}, ErrInvalid
	}

	if seconds < now.Add(-maxAge).Unix() {
		return Identity{}, ErrExpired
	}
	user.AuthDate = time.Unix(seconds, 0).UTC()
	return user, nil
}
