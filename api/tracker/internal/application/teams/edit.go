package teams

import (
	"context"

	"bugtracker/tracker/internal/application"
	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/application/ports"
	"bugtracker/tracker/internal/domain"
)

type Edit struct {
	*application.Runtime
}

func (s Edit) Execute(ctx context.Context, p ports.Principal, teamID, key string, revision int64, in dto.TeamInput) (dto.MutationResult, error) {
	c := commandData{Action: "edit", Revision: revision, Team: in}
	return change(s.Runtime, ctx, p, teamID, key, c, true, true, func(r ports.Repositories, t *domain.Team, m domain.Membership) (string, bool, error) {
		if err := validateTeam(&in); err != nil {
			return "", false, err
		}

		t.Name = in.Name
		t.TimeZone = in.TimeZone

		return "", false, nil
	})
}
