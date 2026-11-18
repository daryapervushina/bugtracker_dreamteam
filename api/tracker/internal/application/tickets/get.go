package tickets

import (
	"context"

	"bugtracker/tracker/internal/application"
	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/application/ports"
	"bugtracker/tracker/internal/domain"
)

type Get struct {
	*application.Runtime
}

func (s Get) Execute(ctx context.Context, p ports.Principal, team, id string) (dto.TicketView, error) {
	var out dto.TicketView

	err := s.ReadTeam(ctx, p, team, func(r ports.Repositories, t domain.Team, m domain.Membership) error {
		if e := application.ValidID(id, "ticket_id"); e != nil {
			return e
		}

		v, e := r.Tickets.Ticket(ctx, team, id, false)
		if e != nil {
			return e
		}

		out, e = ticketView(s.Runtime, ctx, r, v, m, t.Archived)

		return e
	})

	return out, err
}
