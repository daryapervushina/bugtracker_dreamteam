package tickets

import (
	"context"

	"bugtracker/tracker/internal/application"
	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/application/ports"
	"bugtracker/tracker/internal/domain"
)

type Create struct {
	*application.Runtime
}

func (s Create) Execute(ctx context.Context, p ports.Principal, team, project, key string, in dto.TicketInput, assignee *string) (dto.MutationResult, error) {
	return s.Mutate(ctx, p, team, key, "ticket.create:"+project, struct {
		Data     dto.TicketInput
		Assignee *string
	}{in, assignee}, false, func(r ports.Repositories, t *domain.Team, m domain.Membership) (any, error) {
		if !m.CanTest() {
			return nil, domain.Forbidden()
		}

		if err := t.Writable(); err != nil {
			return nil, err
		}

		if err := application.ValidID(project, "project_id"); err != nil {
			return nil, err
		}

		if _, err := r.Projects.Project(ctx, team, project, false); err != nil {
			return nil, err
		}

		data := in.Domain()
		if err := data.Validate(); err != nil {
			return nil, err
		}

		now := s.Now()
			if data.Deadline != nil && data.Deadline.Before(now) {
				return nil, domain.Invalid("deadline", "Плановый срок не может быть в прошлом")
		}

		if assignee != nil {
			if err := targetMember(ctx, r, team, *assignee, false); err != nil {
				return nil, err
			}
		}

		number, err := r.Projects.NextTicketNumber(ctx, team, project)
		if err != nil {
			return nil, err
		}

		ticket := domain.Ticket{
			ID:         application.NewID(),
			TeamID:     team,
			ProjectID:  project,
			Number:     number,
			Data:       data,
			Status:     domain.Queued,
			AuthorID:   p.UserID,
			ReviewerID: p.UserID,
			AssigneeID: assignee,
			CreatedAt:  now,
			UpdatedAt:  now,
			Cycle: domain.Cycle{
				ID:             application.NewID(),
				Number:         1,
				OpenedBy:       p.UserID,
				OpenedAt:       now,
				PlanningReason: data.PlanningReason,
				Deadline:       data.Deadline,
			},
		}
		if err = r.Tickets.InsertTicket(ctx, ticket); err != nil {
			return nil, err
		}

		if err = attach(s.Runtime, ctx, r, p, ticket, data.AttachmentIDs); err != nil {
			return nil, err
		}

		if err = record(s.Runtime, ctx, r, p, ticket, "ticket.created", nil, ticketAudit(ticket)); err != nil {
			return nil, err
		}

		return ticketView(s.Runtime, ctx, r, ticket, m, false)
	})
}
