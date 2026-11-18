package dto

import (
	"encoding/json"
	"time"
)

type HistoryView struct {
	ID         string          `json:"id"`
	TeamID     string          `json:"team_id"`
	TicketID   string          `json:"ticket_id"`
	Revision   int64           `json:"revision"`
	ActorID    string          `json:"actor_id"`
	Kind       string          `json:"kind"`
	Changes    json.RawMessage `json:"changes"`
	RecordedAt time.Time       `json:"recorded_at"`
}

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
