package teams

import (
	"context"

	"bugtracker/tracker/internal/application"
	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/application/ports"
	"bugtracker/tracker/internal/domain"
)

type UpdateMember struct {
	*application.Runtime
}

func (s UpdateMember) Execute(ctx context.Context, p ports.Principal, teamID, key string, revision int64, target string, in dto.MemberInput) (dto.MutationResult, error) {
	c := commandData{Action: "update_member", Revision: revision, TargetID: target, Member: in}
	return change(s.Runtime, ctx, p, teamID, key, c, true, true, func(r ports.Repositories, t *domain.Team, m domain.Membership) (string, bool, error) {
		old, err := activeMember(ctx, r, t.ID, target)
		if err != nil {
			return "", false, err
		}

		next, err := membership(in, t.ID, target)
		if err != nil {
			return "", false, err
		}

		return target, false, replaceMember(ctx, r, old, next)
	})
}
