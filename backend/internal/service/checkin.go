package service

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"math/big"
	"sync"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
)

var (
	ErrWrongCode       = errors.New("invalid or inactive check-in code")
	ErrNotRegistered   = errors.New("registration required")
	ErrTooManyAttempts = errors.New("check-in attempts exhausted")
	ErrCodeUsed        = errors.New("check-in code previously issued")
	ErrCheckinDisabled = errors.New("check-in requires CHECKIN_SECRET or TELEGRAM_BOT_TOKEN")
)

type Attendance struct {
	ID, ActivityID, SessionID string
	CheckedInAt               time.Time
}

type Visit struct {
	Attendance
	Title, Art, Color string
	StartsAt          time.Time
	IsDemo            bool
}

type checkinStore interface {
	ReplaceCode(context.Context, string, []byte, time.Duration) (time.Time, error)
	ConfirmAttendance(context.Context, int64, string, []byte) (Attendance, error)
	Visits(context.Context, int64) ([]Visit, error)
}

type attempts struct {
	until time.Time
	count int
}

type Checkins struct {
	store   checkinStore
	key     []byte
	mu      sync.Mutex
	users   map[int64]attempts
	cleanup time.Time
}

func NewCheckins(store checkinStore, secret string) *Checkins {
	return &Checkins{store: store, key: []byte(secret), users: make(map[int64]attempts)}
}

func (s *Checkins) hash(session, code string) []byte {
	mac := hmac.New(sha256.New, s.key)
	mac.Write([]byte("itam-checkin:v1:" + session + ":" + code))
	return mac.Sum(nil)
}

func (s *Checkins) Issue(ctx context.Context, session string, ttl time.Duration) (string, time.Time, error) {
	if len(s.key) == 0 {
		return "", time.Time{}, ErrCheckinDisabled
	}
	if session == "" {
		return "", time.Time{}, domain.ErrResourceNotFound
	}
	if ttl < time.Second {
		return "", time.Time{}, errors.New("ttl must be at least one second")
	}
	for i := 0; i < 5; i++ {
		n, err := rand.Int(rand.Reader, big.NewInt(1000000))
		if err != nil {
			return "", time.Time{}, err
		}
		code := fmt.Sprintf("%06d", n.Int64())
		expires, err := s.store.ReplaceCode(ctx, session, s.hash(session, code), ttl)
		if errors.Is(err, ErrCodeUsed) {
			continue
		}
		if err != nil {
			return "", time.Time{}, err
		}
		return code, expires, nil
	}
	return "", time.Time{}, ErrCodeUsed
}

func (s *Checkins) allow(uid int64, now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !now.Before(s.cleanup) {
		for id, a := range s.users {
			if !now.Before(a.until) {
				delete(s.users, id)
			}
		}
		s.cleanup = now.Add(time.Minute)
	}
	a := s.users[uid]
	if !now.Before(a.until) {
		a = attempts{until: now.Add(time.Minute)}
	}
	if a.count >= 10 {
		return false
	}
	a.count++
	s.users[uid] = a
	return true
}

func (s *Checkins) Confirm(ctx context.Context, uid int64, session, code string) (Attendance, error) {
	if len(s.key) == 0 {
		return Attendance{}, ErrCheckinDisabled
	}
	if !s.allow(uid, time.Now()) {
		return Attendance{}, ErrTooManyAttempts
	}
	return s.store.ConfirmAttendance(ctx, uid, session, s.hash(session, code))
}

func (s *Checkins) Visits(ctx context.Context, uid int64) ([]Visit, error) {
	return s.store.Visits(ctx, uid)
}
