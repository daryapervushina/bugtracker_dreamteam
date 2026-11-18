package teams

import (
	"context"

	"bugtracker/tracker/internal/application"
	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/application/ports"
	"bugtracker/tracker/internal/domain"
)

type AddMember struct {
	*application.Runtime
}

func (s AddMember) Execute(ctx context.Context, p ports.Principal, teamID, key string, revision int64, in dto.MemberInput) (dto.MutationResult, error) {
	c := commandData{Action: "add_member", Revision: revision, Member: in}
	return change(s.Runtime, ctx, p, teamID, key, c, true, true, func(r ports.Repositories, t *domain.Team, m domain.Membership) (string, bool, error) {
		email, err := application.NormalizeEmail(in.Email)
		if err != nil {
			return "", false, err
		}

		u, err := r.Users.UserByEmail(ctx, email, false)
		if err != nil {
			return "", false, err
		}

		old, err := r.Teams.Membership(ctx, t.ID, u.ID)
		if err == nil && old.Active {
			return "", false, domain.Fail("already_member", "Пользователь уже состоит в команде")
		}

		if err != nil && !application.Missing(err) {
			return "", false, err
		}

		next, err := membership(in, t.ID, u.ID)
		if err != nil {
			return "", false, err
		}

		return u.ID, false, r.Teams.PutMembership(ctx, next)
	})
}
