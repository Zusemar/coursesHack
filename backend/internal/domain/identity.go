package domain

import (
	"errors"
	"time"
)

var (
	ErrAuthInvalid = errors.New("invalid authorization")
	ErrAuthExpired = errors.New("expired authorization")
)

// DevIdentityID is outside the range of Telegram user IDs.
const DevIdentityID int64 = 1 << 52

// Identity comes from verified authentication and may refresh the profile name.
type Identity struct {
	ID        int64
	FirstName string
	LastName  string
	AuthDate  time.Time
}
