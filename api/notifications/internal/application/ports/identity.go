package ports

import (
	"context"
	"time"
)

type Principal struct {
	UserID      string    `json:"user_id"`
	SessionID   string    `json:"session_id"`
	ExpiresAt   time.Time `json:"expires_at"`
	AccessToken string    `json:"-"`
}
type Identity interface {
	Authenticate(context.Context, string) (Principal, error)
}
type Access interface {
	Authorize(context.Context, Principal, string) error
}
