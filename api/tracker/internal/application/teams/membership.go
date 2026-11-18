package teams

import (
	"context"

	"bugtracker/tracker/internal/application"
	"bugtracker/tracker/internal/application/ports"
	"bugtracker/tracker/internal/domain"
)

func activeMember(ctx context.Context, r ports.Repositories, teamID, userID string) (domain.Membership, error) {
	if err := application.ValidID(userID, "user_id"); err != nil {
		return domain.Membership{}, err
	}

	m, err := r.Teams.Membership(ctx, teamID, userID)
	if err != nil {
		return m, err
	}

	if !m.Active {
		return m, domain.NotFound()
	}

	return m, nil
}

func replaceMember(ctx context.Context, r ports.Repositories, old, next domain.Membership) error {
	if old.Owner && (!next.Owner || !next.Active) {
		count, err := r.Teams.OwnerCount(ctx, old.TeamID)
		if err != nil {
			return err
		}

		if count <= 1 {
			return domain.Fail("last_owner", "В команде должен остаться владелец")
		}
	}

	return r.Teams.PutMembership(ctx, next)
}
