package ports

import (
	"context"
	"time"

	"bugtracker/tracker/internal/domain"
)

type Principal struct {
	UserID      string    `json:"user_id"`
	SessionID   string    `json:"session_id"`
	ExpiresAt   time.Time `json:"expires_at"`
	AccessToken string    `json:"-"`
}

type UserRepository interface {
	UsersByID(context.Context, []string) (map[string]domain.User, error)
	UserByEmail(context.Context, string, bool) (domain.User, error)
	UserByID(context.Context, string, bool) (domain.User, error)
}
