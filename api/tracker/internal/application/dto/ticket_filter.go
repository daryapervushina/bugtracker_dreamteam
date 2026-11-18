package dto

import "time"

type TicketFilter struct {
	TeamID, ProjectID, Text, Status, Priority, AssigneeID, UserID, Cursor string
	Mine, Overdue, Tester, Developer                                      bool
	DeadlineFrom, DeadlineTo                                              *time.Time
	Limit                                                                 int
	Now                                                                   time.Time
	After                                                                 *TicketCursor
}

type TicketCursor struct {
	ID        string     `json:"id"`
	Priority  string     `json:"priority"`
	Deadline  *time.Time `json:"deadline"`
	CreatedAt time.Time  `json:"created_at"`
	Filter    string     `json:"filter"`
}

type TicketPage struct {
	Items      []TicketSummary `json:"items"`
	NextCursor string          `json:"next_cursor,omitempty"`
}
