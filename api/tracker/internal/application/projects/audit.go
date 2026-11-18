package projects

import (
	"context"
	"encoding/json"

	"bugtracker/tracker/internal/application"
	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/application/mapping"
	"bugtracker/tracker/internal/application/ports"
	"bugtracker/tracker/internal/domain"
)

type saveInput struct {
	Revision int64
	Data     dto.ProjectInput
}

func recordProject(s *application.Runtime, ctx context.Context, r ports.Repositories, p ports.Principal, v domain.Project, kind string) error {
	data, err := json.Marshal(mapping.ToProjectView(v))
	if err != nil {
		return err
	}

	return r.Teams.AppendTeamEvent(ctx, application.NewID(), v.TeamID, p.UserID, kind, data, s.Now())
}
