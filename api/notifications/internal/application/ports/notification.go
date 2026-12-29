package ports

import (
	"context"
	"time"

	"bugtracker/notifications/internal/application/dto"
)

type Repository interface {
	Receive(context.Context, dto.Delivery) error
	Notifications(context.Context, string, string, int64, bool, bool, int) ([]dto.NotificationView, error)
	UnreadCount(context.Context, string, string) (int, error)
	SequenceHead(context.Context, string, string) (int64, error)
	MarkRead(context.Context, string, string, string, time.Time) error
}
type Signal struct {
	Kind      string `json:"kind"`
	TeamID    string `json:"team_id,omitempty"`
	UserID    string `json:"user_id,omitempty"`
	SessionID string `json:"session_id,omitempty"`
}
