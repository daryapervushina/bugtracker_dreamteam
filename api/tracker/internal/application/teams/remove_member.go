package teams

import (
	"context"

	"bugtracker/tracker/internal/application"
	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/application/ports"
	"bugtracker/tracker/internal/domain"
)

type RemoveMember struct {
	*application.Runtime
}

func (s RemoveMember) Execute(ctx context.Context, p ports.Principal, teamID, key string, revision int64, target string) (dto.MutationResult, error) {
	c := commandData{Action: "remove_member", Revision: revision, TargetID: target}
	return change(s.Runtime, ctx, p, teamID, key, c, true, true, func(r ports.Repositories, t *domain.Team, m domain.Membership) (string, bool, error) {
		old, err := activeMember(ctx, r, t.ID, target)
		if err != nil {
			return "", false, err
		}

		next := old
		next.Active = false
		next.Owner = false

		return target, target == p.UserID, replaceMember(ctx, r, old, next)
	})
}
