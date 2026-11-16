package ports

import (
	"context"
	"time"

	"bugtracker/auth/internal/domain"
)

type Principal struct {
	UserID    string    `json:"user_id"`
	SessionID string    `json:"session_id"`
	ExpiresAt time.Time `json:"expires_at"`
}

type UserRepository interface {
	UsersByID(context.Context, []string) ([]domain.User, error)
	InsertUser(context.Context, domain.User) error
	UserByEmail(context.Context, string, bool) (domain.User, error)
	UserByID(context.Context, string, bool) (domain.User, error)
	UpdatePassword(context.Context, string, string) error
}

type SessionRepository interface {
	InsertSession(context.Context, domain.Session) error
	Session(context.Context, string, bool) (domain.Session, error)
	InsertRefresh(context.Context, domain.RefreshToken) error
	Refresh(context.Context, string) (domain.RefreshToken, error)
	UseRefresh(context.Context, string, time.Time) error
	RevokeSession(context.Context, string, time.Time) error
	RevokeUserSessions(context.Context, string, time.Time) error
}

type Security interface {
	HashPassword(string) (string, error)
	CheckPassword(string, string) bool
	IssueAccess(Principal, time.Time, time.Time) (string, error)
	ParseAccess(string, time.Time) (Principal, error)
	NewRefresh() (string, error)
	HashRefresh(string) string
}
