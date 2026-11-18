package projects

import (
	"context"

	"bugtracker/tracker/internal/application"
	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/application/mapping"
	"bugtracker/tracker/internal/application/ports"
	"bugtracker/tracker/internal/domain"
)

type List struct {
	*application.Runtime
}

func (s List) Execute(ctx context.Context, p ports.Principal, team, cursor string, limit int) (dto.ProjectPage, error) {
	out := dto.ProjectPage{Items: []dto.ProjectView{}}

	if cursor != "" {
		if e := application.ValidID(cursor, "cursor"); e != nil {
			return out, e
		}
	}

	err := s.ReadTeam(ctx, p, team, func(r ports.Repositories, _ domain.Team, _ domain.Membership) error {
		items, e := r.Projects.Projects(ctx, team, limit+1, cursor)
		if e != nil {
			return e
		}

		if len(items) > limit {
			items = items[:limit]
			out.NextCursor = items[len(items)-1].ID
		}

		for _, v := range items {
			out.Items = append(out.Items, mapping.ToProjectView(v))
		}

		return nil
	})

	return out, err
}
