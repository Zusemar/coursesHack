package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
)

const (
	maxAge     = 24 * time.Hour
	futureSkew = time.Minute
)

type telegramUser struct {
	ID        int64  `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

type TelegramVerifier struct {
	key []byte
}

func NewTelegramVerifier(botToken string) TelegramVerifier {
	var verifier TelegramVerifier
	if botToken != "" {
		key := hmac.New(sha256.New, []byte("WebAppData"))
		key.Write([]byte(botToken))
		verifier.key = key.Sum(nil)
	}
	return verifier
}

func (v TelegramVerifier) VerifyInitData(data string, now time.Time) (domain.Identity, error) {
	if len(v.key) == 0 {
		return domain.Identity{}, domain.ErrAuthInvalid
	}
	fields, err := url.ParseQuery(data)
	if err != nil {
		return domain.Identity{}, domain.ErrAuthInvalid
	}
	hash, err := hex.DecodeString(fields.Get("hash"))
	if err != nil || len(hash) != sha256.Size {
		return domain.Identity{}, domain.ErrAuthInvalid
	}

	keys := make([]string, 0, len(fields))
	for key, values := range fields {
		// A field must encode exactly one line of the signed string.
		if len(values) != 1 || key == "" || strings.ContainsAny(key, "=\r\n") || strings.ContainsAny(values[0], "\r\n") {
			return domain.Identity{}, domain.ErrAuthInvalid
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
	mac := hmac.New(sha256.New, v.key)
	mac.Write([]byte(strings.Join(lines, "\n")))
	if !hmac.Equal(hash, mac.Sum(nil)) {
		return domain.Identity{}, domain.ErrAuthInvalid
	}

	seconds, err := strconv.ParseInt(fields.Get("auth_date"), 10, 64)
	if err != nil || seconds <= 0 || seconds > now.Add(futureSkew).Unix() {
		return domain.Identity{}, domain.ErrAuthInvalid
	}
	var user telegramUser
	rawUser := fields.Get("user")
	if !utf8.ValidString(rawUser) || json.Unmarshal([]byte(rawUser), &user) != nil ||
		user.ID <= 0 || user.ID >= domain.DevIdentityID || strings.TrimSpace(user.FirstName) == "" ||
		strings.ContainsRune(user.FirstName, 0) || strings.ContainsRune(user.LastName, 0) {
		return domain.Identity{}, domain.ErrAuthInvalid
	}

	if seconds < now.Add(-maxAge).Unix() {
		return domain.Identity{}, domain.ErrAuthExpired
	}
	return domain.Identity{ID: user.ID, FirstName: user.FirstName, LastName: user.LastName, AuthDate: time.Unix(seconds, 0).UTC()}, nil
}
