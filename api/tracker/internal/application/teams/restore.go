package teams

import (
	"context"

	"bugtracker/tracker/internal/application"
	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/application/ports"
	"bugtracker/tracker/internal/domain"
)

type Restore struct {
	*application.Runtime
}

func (s Restore) Execute(ctx context.Context, p ports.Principal, teamID, key string, revision int64) (dto.MutationResult, error) {
	c := commandData{Action: "restore", Revision: revision}
	return change(s.Runtime, ctx, p, teamID, key, c, true, false, func(r ports.Repositories, t *domain.Team, m domain.Membership) (string, bool, error) {
		if !t.Archived {
			return "", false, domain.State()
		}

		t.Archived = false

		return "", false, nil
	})
}
