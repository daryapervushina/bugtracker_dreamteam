package dto

import (
	"time"

	"bugtracker/tracker/internal/domain"
)

type TicketInput struct {
	Title          string     `json:"title"`
	Description    string     `json:"description"`
	Steps          []string   `json:"steps"`
	ExpectedResult string     `json:"expected_result"`
	ActualResult   string     `json:"actual_result"`
	Priority       string     `json:"priority"`
	PlanningReason string     `json:"planning_reason"`
	Deadline       *time.Time `json:"deadline"`
	AttachmentIDs  []string   `json:"attachment_ids"`
}

func (i TicketInput) Domain() domain.TicketData {
	return domain.TicketData{
		Title:          i.Title,
		Description:    i.Description,
		Steps:          i.Steps,
		ExpectedResult: i.ExpectedResult,
		ActualResult:   i.ActualResult,
		Priority:       i.Priority,
		PlanningReason: i.PlanningReason,
		Deadline:       i.Deadline,
		AttachmentIDs:  i.AttachmentIDs,
	}
}

type LinkInput struct {
	Kind string `json:"kind"`
	URL  string `json:"url"`
}

type FixInput struct {
	Links   []LinkInput `json:"links"`
	Build   string      `json:"build"`
	Tag     string      `json:"tag"`
	Comment string      `json:"comment"`
}

type ReviewInput struct {
	Result string `json:"result"`
	Reason string `json:"reason"`
}

type ReopenInput struct {
	Reason         string     `json:"reason"`
	PlanningReason string     `json:"planning_reason"`
	Deadline       *time.Time `json:"deadline"`
}

type ReleaseInput struct {
	Version       string `json:"version"`
	PublishedDate string `json:"published_date"`
	URL           string `json:"url"`
	Published     bool   `json:"published"`
}
