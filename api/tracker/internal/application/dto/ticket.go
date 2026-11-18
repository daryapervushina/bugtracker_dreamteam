package dto

import (
	"time"

	"bugtracker/tracker/internal/domain"
)

type ReviewView struct {
	Result     string    `json:"result"`
	Reason     string    `json:"reason,omitempty"`
	AuthorID   string    `json:"author_id"`
	RecordedAt time.Time `json:"recorded_at"`
}

type AttemptView struct {
	ID               string      `json:"id"`
	CycleID          string      `json:"cycle_id"`
	Number           int         `json:"number"`
	AuthorID         string      `json:"author_id"`
	SubmittedAt      time.Time   `json:"submitted_at"`
	DeadlineSnapshot *time.Time  `json:"deadline_snapshot"`
	Timing           string      `json:"timing"`
	Links            []LinkInput `json:"links"`
	Build            string      `json:"build,omitempty"`
	Tag              string      `json:"tag,omitempty"`
	Comment          string      `json:"comment,omitempty"`
	Review           *ReviewView `json:"review"`
}

type ReleaseView struct {
	Version       string    `json:"version"`
	PublishedDate string    `json:"published_date"`
	URL           string    `json:"url,omitempty"`
	RecordedBy    string    `json:"recorded_by"`
	RecordedAt    time.Time `json:"recorded_at"`
}

type CycleView struct {
	ID               string       `json:"id"`
	Number           int          `json:"number"`
	Current          bool         `json:"current"`
	OpenedBy         string       `json:"opened_by"`
	OpenedAt         time.Time    `json:"opened_at"`
	Reason           string       `json:"reason,omitempty"`
	PlanningReason   string       `json:"planning_reason,omitempty"`
	Deadline         *time.Time   `json:"deadline"`
	FirstSubmittedAt *time.Time   `json:"first_submitted_at"`
	ClosedAt         *time.Time   `json:"closed_at"`
	Release          *ReleaseView `json:"release"`
}

type TicketView struct {
	ID        string `json:"id"`
	TeamID    string `json:"team_id"`
	ProjectID string `json:"project_id"`
	Number    int    `json:"number"`
	TicketInput
	Status           domain.Status    `json:"status"`
	AuthorID         string           `json:"author_id"`
	ReviewerID       string           `json:"reviewer_id"`
	AssigneeID       *string          `json:"assignee_id"`
	Revision         int64            `json:"revision"`
	CreatedAt        time.Time        `json:"created_at"`
	UpdatedAt        time.Time        `json:"updated_at"`
	Overdue          bool             `json:"overdue"`
	CurrentCycle     CycleView        `json:"current_cycle"`
	LatestAttempt    *AttemptView     `json:"latest_attempt"`
	Attachments      []AttachmentView `json:"attachments"`
	AvailableActions []string         `json:"available_actions"`
}

type TicketSummary struct {
	ID               string        `json:"id"`
	ProjectID        string        `json:"project_id"`
	Number           int           `json:"number"`
	Title            string        `json:"title"`
	Status           domain.Status `json:"status"`
	Priority         string        `json:"priority"`
	AssigneeID       *string       `json:"assignee_id"`
	ReviewerID       string        `json:"reviewer_id"`
	Deadline         *time.Time    `json:"deadline"`
	FirstSubmittedAt *time.Time    `json:"first_submitted_at"`
	CreatedAt        time.Time     `json:"created_at"`
	Revision         int64         `json:"revision"`
	Overdue          bool          `json:"overdue"`
}

type AttemptPage struct {
	Items      []AttemptView `json:"items"`
	NextCursor int           `json:"next_cursor,omitempty"`
}

type CyclePage struct {
	Items      []CycleView `json:"items"`
	NextCursor int         `json:"next_cursor,omitempty"`
}

type HistoryPage struct {
	Items      []HistoryView `json:"items"`
	NextCursor *int64        `json:"next_cursor,omitempty"`
}
