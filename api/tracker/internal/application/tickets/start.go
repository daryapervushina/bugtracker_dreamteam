package tickets

import (
	"context"
	"time"

	"bugtracker/tracker/internal/application"
	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/application/ports"
	"bugtracker/tracker/internal/domain"
)

type Start struct {
	*application.Runtime
}

func (s Start) Execute(ctx context.Context, p ports.Principal, team, id, key string, revision int64) (dto.MutationResult, error) {
	c := commandData{Action: "start", Revision: revision}
	return change(s.Runtime, ctx, p, team, id, key, c, func(r ports.Repositories, tenant domain.Team, m domain.Membership, t *domain.Ticket, now time.Time) (func() error, error) {
		if !m.CanDevelop() {
			return nil, domain.Forbidden()
		}

		return nil, t.Start(p.UserID)
	})
}
