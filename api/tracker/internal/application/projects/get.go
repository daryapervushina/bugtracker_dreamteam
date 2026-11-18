package projects

import (
	"context"

	"bugtracker/tracker/internal/application"
	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/application/mapping"
	"bugtracker/tracker/internal/application/ports"
	"bugtracker/tracker/internal/domain"
)

type Get struct {
	*application.Runtime
}

func (s Get) Execute(ctx context.Context, p ports.Principal, team, id string) (dto.ProjectView, error) {
	if e := application.ValidID(id, "project_id"); e != nil {
		return dto.ProjectView{}, e
	}

	var out dto.ProjectView

	err := s.ReadTeam(ctx, p, team, func(r ports.Repositories, _ domain.Team, _ domain.Membership) error {
		v, e := r.Projects.Project(ctx, team, id, false)
		out = mapping.ToProjectView(v)

		return e
	})

	return out, err
}
