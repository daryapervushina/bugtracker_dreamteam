package teams

import (
	"context"

	"bugtracker/tracker/internal/application"
	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/application/mapping"
	"bugtracker/tracker/internal/application/ports"
)

type ListMembers struct {
	*application.Runtime
}

func (s ListMembers) Execute(ctx context.Context, p ports.Principal, id string) (dto.MembersView, error) {
	var out dto.MembersView

	err := s.Store.Do(ctx, func(r ports.Repositories) error {
		t, m, e := application.Access(ctx, r, p, id, "SHARE", s.Now())
		if e != nil {
			return e
		}

		members, e := r.Teams.Members(ctx, id)
		if e != nil {
			return e
		}

		ids := make([]string, 0, len(members))
		for _, member := range members {
			if member.Membership.Active || m.Owner {
				ids = append(ids, member.Membership.UserID)
			}
		}
		users, e := r.Users.UsersByID(ctx, ids)
		if e != nil {
			return e
		}

		out = dto.MembersView{Items: []dto.MemberView{}, Revision: t.Revision}
		for _, v := range members {
			if !v.Membership.Active && !m.Owner {
				continue
			}

			user := users[v.Membership.UserID]
			item := dto.MemberView{
				UserID:  v.Membership.UserID,
				Name:    user.Name,
				Roles:   mapping.Roles(v.Membership),
				IsOwner: v.Membership.Owner,
				Active:  v.Membership.Active,
			}

			if m.Owner {
				item.Email = user.Email
			}

			out.Items = append(out.Items, item)
		}

		return nil
	})

	return out, err
}
