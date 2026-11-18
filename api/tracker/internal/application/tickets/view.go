package tickets

import (
	"context"

	"bugtracker/tracker/internal/application"
	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/application/mapping"
	"bugtracker/tracker/internal/application/ports"
	"bugtracker/tracker/internal/domain"
)

func ticketView(s *application.Runtime, ctx context.Context, r ports.Repositories, t domain.Ticket, m domain.Membership, archived bool) (dto.TicketView, error) {
	files, err := r.Files.Attachments(ctx, t.TeamID, t.ID, false)
	if err != nil {
		return dto.TicketView{}, err
	}

	ids := []string{}
	for _, f := range files {
		ids = append(ids, f.ID)
	}

	v := dto.TicketView{
		ID:        t.ID,
		TeamID:    t.TeamID,
		ProjectID: t.ProjectID,
		Number:    t.Number,
		TicketInput: dto.TicketInput{
			Title:          t.Data.Title,
			Description:    t.Data.Description,
			Steps:          t.Data.Steps,
			ExpectedResult: t.Data.ExpectedResult,
			ActualResult:   t.Data.ActualResult,
			Priority:       t.Data.Priority,
			PlanningReason: t.Data.PlanningReason,
			Deadline:       t.Data.Deadline,
			AttachmentIDs:  ids,
		},
		Status:           t.Status,
		AuthorID:         t.AuthorID,
		ReviewerID:       t.ReviewerID,
		AssigneeID:       t.AssigneeID,
		Revision:         t.Revision,
		CreatedAt:        t.CreatedAt,
		UpdatedAt:        t.UpdatedAt,
		CurrentCycle:     mapping.ToCycleView(t.Cycle, true, t.Release),
		Attachments:      files,
		AvailableActions: []string{},
	}
	v.Overdue = t.Cycle.Deadline != nil && t.Cycle.FirstSubmittedAt == nil && s.Now().After(*t.Cycle.Deadline)

	if t.LatestAttempt != nil {
		a := mapping.ToAttemptView(*t.LatestAttempt)
		v.LatestAttempt = &a
	}

	if archived {
		return v, nil
	}

	if m.CanTest() {
		v.AvailableActions = append(v.AvailableActions, "change_reviewer")

		if t.Editable() {
			v.AvailableActions = append(v.AvailableActions, "edit", "assign")
		}

		if t.Status == domain.Closed {
			v.AvailableActions = append(v.AvailableActions, "reopen")
		}

		if t.Status == domain.InReview && t.ReviewerID == m.UserID {
			v.AvailableActions = append(v.AvailableActions, "review")
		}
	}

	if m.CanDevelop() {
		if (t.Status == domain.Queued && (t.AssigneeID == nil || *t.AssigneeID == m.UserID)) || (t.Status == domain.Returned && t.AssigneeID != nil && *t.AssigneeID == m.UserID) {
			v.AvailableActions = append(v.AvailableActions, "start")
		}

		if t.Status == domain.InProgress && t.AssigneeID != nil && *t.AssigneeID == m.UserID {
			v.AvailableActions = append(v.AvailableActions, "submit")
		}

		if t.Status == domain.Closed && t.Release == nil {
			v.AvailableActions = append(v.AvailableActions, "record_release")
		}
	}

	return v, nil
}
