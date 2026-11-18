package tickets

import (
	"bytes"
	"context"
	"time"

	"bugtracker/tracker/internal/application"
	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/application/ports"
	"bugtracker/tracker/internal/domain"
)

type commandData struct {
	Action    string
	Revision  int64
	Data      dto.TicketInput
	TargetID  *string
	Fix       dto.FixInput
	Review    dto.ReviewInput
	AttemptID string
	Reopen    dto.ReopenInput
	Release   dto.ReleaseInput
	CycleID   string
}

type ticketChange func(ports.Repositories, domain.Team, domain.Membership, *domain.Ticket, time.Time) (func() error, error)

func change(s *application.Runtime, ctx context.Context, p ports.Principal, team, id, key string, c commandData, apply ticketChange) (dto.MutationResult, error) {
	return s.Mutate(ctx, p, team, key, "ticket."+c.Action+":"+id, c, false, func(r ports.Repositories, tenant *domain.Team, m domain.Membership) (any, error) {
		if err := tenant.Writable(); err != nil {
			return nil, err
		}

		if err := application.ValidID(id, "ticket_id"); err != nil {
			return nil, err
		}

		t, err := r.Tickets.Ticket(ctx, team, id, true)
		if err != nil {
			return nil, err
		}

		if err = domain.CheckRevision(t.Revision, c.Revision); err != nil {
			return nil, err
		}

		before := ticketAudit(t)

		now := s.Now()
		afterSave, err := apply(r, *tenant, m, &t, now)
		if err != nil {
			return nil, err
		}

		after := ticketAudit(t)
		if bytes.Equal(before, after) {
			return ticketView(s, ctx, r, t, m, false)
		}

		t.Revision++
		t.UpdatedAt = now
		if err = r.Tickets.SaveTicket(ctx, t, c.Revision); err != nil {
			return nil, err
		}

		if afterSave != nil {
			if err = afterSave(); err != nil {
				return nil, err
			}
		}

		if err = record(s, ctx, r, p, t, "ticket."+c.Action, before, after); err != nil {
			return nil, err
		}

		return ticketView(s, ctx, r, t, m, false)
	})
}
