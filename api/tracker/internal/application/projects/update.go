package projects

import (
	"context"

	"bugtracker/tracker/internal/application"
	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/application/mapping"
	"bugtracker/tracker/internal/application/ports"
	"bugtracker/tracker/internal/domain"
)

type Update struct {
	*application.Runtime
}

func (s Update) Execute(ctx context.Context, p ports.Principal, teamID, id, key string, revision int64, in dto.ProjectInput) (dto.MutationResult, error) {
	return s.Mutate(ctx, p, teamID, key, "project.save:"+id, saveInput{Revision: revision, Data: in}, false, func(r ports.Repositories, t *domain.Team, _ domain.Membership) (any, error) {
		if err := t.Writable(); err != nil {
			return nil, err
		}

		next, err := projectData(in)
		if err != nil {
			return nil, err
		}

		if err = application.ValidID(id, "project_id"); err != nil {
			return nil, err
		}

		old, err := r.Projects.Project(ctx, teamID, id, true)
		if err != nil {
			return nil, err
		}

		if err = domain.CheckRevision(old.Revision, revision); err != nil {
			return nil, err
		}

		next.ID = old.ID
		next.TeamID = old.TeamID
		next.AuthorID = old.AuthorID
		next.CreatedAt = old.CreatedAt
		next.Revision = old.Revision + 1
		if err = r.Projects.SaveProject(ctx, next, revision); err != nil {
			return nil, err
		}

		if err = recordProject(s.Runtime, ctx, r, p, next, "project.updated"); err != nil {
			return nil, err
		}

		return mapping.ToProjectView(next), nil
	})
}
