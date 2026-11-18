package projects

import (
	"context"

	"bugtracker/tracker/internal/application"
	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/application/mapping"
	"bugtracker/tracker/internal/application/ports"
	"bugtracker/tracker/internal/domain"
)

type Create struct {
	*application.Runtime
}

func (s Create) Execute(ctx context.Context, p ports.Principal, teamID, key string, in dto.ProjectInput) (dto.MutationResult, error) {
	return s.Mutate(ctx, p, teamID, key, "project.save:", saveInput{Data: in}, false, func(r ports.Repositories, t *domain.Team, _ domain.Membership) (any, error) {
		if err := t.Writable(); err != nil {
			return nil, err
		}

		next, err := projectData(in)
		if err != nil {
			return nil, err
		}

		next.ID = application.NewID()
		next.TeamID = teamID
		next.AuthorID = p.UserID
		next.CreatedAt = s.Now()
		if err = r.Projects.InsertProject(ctx, next); err != nil {
			return nil, err
		}

		if err = recordProject(s.Runtime, ctx, r, p, next, "project.created"); err != nil {
			return nil, err
		}

		return mapping.ToProjectView(next), nil
	})
}
