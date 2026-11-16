package domain

import "time"

type Session struct {
	ID, UserID string
	ExpiresAt  time.Time
	RevokedAt  *time.Time
}

func (s Session) Active(now time.Time) bool {
	return s.RevokedAt == nil && now.Before(s.ExpiresAt)
}

type RefreshToken struct {
	Hash, SessionID string
	ExpiresAt       time.Time
	UsedAt          *time.Time
}
