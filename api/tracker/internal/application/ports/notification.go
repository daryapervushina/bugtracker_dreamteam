package ports

import (
	"context"

	"bugtracker/tracker/internal/application/dto"
)

type EventRepository interface {
	AppendHistory(context.Context, dto.HistoryView) error
	History(context.Context, string, string, int64, int) ([]dto.HistoryView, error)
	Notify(context.Context, dto.NotificationView) error
	Signal(context.Context, Signal) error
}
type Signal struct {
	Kind      string `json:"kind"`
	TeamID    string `json:"team_id,omitempty"`
	UserID    string `json:"user_id,omitempty"`
	SessionID string `json:"session_id,omitempty"`
}
