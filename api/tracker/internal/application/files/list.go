package files

import (
	"context"

	"bugtracker/tracker/internal/application"
	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/application/ports"
	"bugtracker/tracker/internal/domain"
)

type List struct {
	*application.Runtime
}

func (s List) Execute(ctx context.Context, p ports.Principal, team, ticket string, all bool) ([]dto.AttachmentView, error) {
	var out []dto.AttachmentView

	err := s.ReadTeam(ctx, p, team, func(r ports.Repositories, _ domain.Team, _ domain.Membership) error {
		if e := application.ValidID(ticket, "ticket_id"); e != nil {
			return e
		}

		if _, e := r.Tickets.Ticket(ctx, team, ticket, false); e != nil {
			return e
		}

		var e error
		out, e = r.Files.Attachments(ctx, team, ticket, all)

		return e
	})

	return out, err
}
