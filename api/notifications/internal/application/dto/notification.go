package dto

import (
	"time"
)

type NotificationView struct {
	ID        string     `json:"id"`
	TeamID    string     `json:"team_id"`
	UserID    string     `json:"-"`
	TicketID  string     `json:"ticket_id"`
	EventID   string     `json:"event_id"`
	Sequence  int64      `json:"sequence"`
	Kind      string     `json:"kind"`
	Message   string     `json:"message"`
	CreatedAt time.Time  `json:"created_at"`
	ReadAt    *time.Time `json:"read_at"`
}

type NotificationPage struct {
	Items        []NotificationView `json:"items"`
	NextCursor   int64              `json:"next_cursor,omitempty"`
	UnreadCount  int                `json:"unread_count"`
	StreamCursor int64              `json:"stream_cursor"`
}
