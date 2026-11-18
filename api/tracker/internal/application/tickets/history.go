package tickets

import (
	"context"

	"bugtracker/tracker/internal/application"
	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/application/ports"
	"bugtracker/tracker/internal/domain"
)

type History struct {
	*application.Runtime
}

func (s History) Execute(ctx context.Context, p ports.Principal, team, id string, before int64, limit int) (dto.HistoryPage, error) {
	out := dto.HistoryPage{Items: []dto.HistoryView{}}
	err := s.ReadTeam(ctx, p, team, func(r ports.Repositories, _ domain.Team, _ domain.Membership) error {
		if e := application.ValidID(id, "ticket_id"); e != nil {
			return e
		}

		if _, e := r.Tickets.Ticket(ctx, team, id, false); e != nil {
			return e
		}

		rows, e := r.Events.History(ctx, team, id, before, limit+1)
		if e != nil {
			return e
		}

		if len(rows) > limit {
			rows = rows[:limit]
			v := rows[len(rows)-1].Revision
			out.NextCursor = &v
		}

		out.Items = rows

		return nil
	})

	return out, err
}
