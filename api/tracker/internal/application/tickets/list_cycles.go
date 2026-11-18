package tickets

import (
	"context"

	"bugtracker/tracker/internal/application"
	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/application/mapping"
	"bugtracker/tracker/internal/application/ports"
	"bugtracker/tracker/internal/domain"
)

type ListCycles struct {
	*application.Runtime
}

func (s ListCycles) Execute(ctx context.Context, p ports.Principal, team, id string, cursor, limit int) (dto.CyclePage, error) {
	out := dto.CyclePage{Items: []dto.CycleView{}}
	err := s.ReadTeam(ctx, p, team, func(r ports.Repositories, _ domain.Team, _ domain.Membership) error {
		if e := application.ValidID(id, "ticket_id"); e != nil {
			return e
		}

		if _, e := r.Tickets.Ticket(ctx, team, id, false); e != nil {
			return e
		}

		rows, e := r.Tickets.Cycles(ctx, team, id, cursor, limit+1)
		if e != nil {
			return e
		}

		if len(rows) > limit {
			rows = rows[:limit]
			out.NextCursor = rows[len(rows)-1].Cycle.Number
		}

		for _, a := range rows {
			out.Items = append(out.Items, mapping.ToCycleView(a.Cycle, a.Current, a.Release))
		}

		return nil
	})

	return out, err
}
