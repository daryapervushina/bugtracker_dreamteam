package teams

import (
	"context"

	"bugtracker/tracker/internal/application"
	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/application/ports"
	"bugtracker/tracker/internal/domain"
)

type Archive struct {
	*application.Runtime
}

func (s Archive) Execute(ctx context.Context, p ports.Principal, teamID, key string, revision int64) (dto.MutationResult, error) {
	c := commandData{Action: "archive", Revision: revision}
	return change(s.Runtime, ctx, p, teamID, key, c, true, true, func(r ports.Repositories, t *domain.Team, m domain.Membership) (string, bool, error) {
		t.Archived = true
		return "", false, nil
	})
}
