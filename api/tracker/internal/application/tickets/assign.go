package tickets

import (
	"context"
	"time"

	"bugtracker/tracker/internal/application"
	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/application/ports"
	"bugtracker/tracker/internal/domain"
)

type Assign struct {
	*application.Runtime
}

func (s Assign) Execute(ctx context.Context, p ports.Principal, team, id, key string, revision int64, target *string) (dto.MutationResult, error) {
	c := commandData{Action: "assign", Revision: revision, TargetID: target}
	return change(s.Runtime, ctx, p, team, id, key, c, func(r ports.Repositories, tenant domain.Team, m domain.Membership, t *domain.Ticket, now time.Time) (func() error, error) {
		if !m.CanTest() {
			return nil, domain.Forbidden()
		}

		if target != nil {
			if err := targetMember(ctx, r, team, *target, false); err != nil {
				return nil, err
			}
		}

		return nil, t.Assign(target)
	})
}
