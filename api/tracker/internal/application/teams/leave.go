package teams

import (
	"context"

	"bugtracker/tracker/internal/application"
	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/application/ports"
	"bugtracker/tracker/internal/domain"
)

type Leave struct {
	*application.Runtime
}

func (s Leave) Execute(ctx context.Context, p ports.Principal, teamID, key string, revision int64) (dto.MutationResult, error) {
	c := commandData{Action: "leave", Revision: revision}
	return change(s.Runtime, ctx, p, teamID, key, c, false, false, func(r ports.Repositories, t *domain.Team, m domain.Membership) (string, bool, error) {
		old, err := activeMember(ctx, r, t.ID, p.UserID)
		if err != nil {
			return "", false, err
		}

		next := old
		next.Active = false
		next.Owner = false

		return p.UserID, true, replaceMember(ctx, r, old, next)
	})
}
