package tickets

import (
	"context"
	"time"

	"bugtracker/tracker/internal/application"
	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/application/ports"
	"bugtracker/tracker/internal/domain"
)

type Reopen struct {
	*application.Runtime
}

func (s Reopen) Execute(ctx context.Context, p ports.Principal, team, id, key string, revision int64, in dto.ReopenInput) (dto.MutationResult, error) {
	c := commandData{Action: "reopen", Revision: revision, Reopen: in}
	return change(s.Runtime, ctx, p, team, id, key, c, func(r ports.Repositories, tenant domain.Team, m domain.Membership, t *domain.Ticket, now time.Time) (func() error, error) {
		if !m.CanTest() {
			return nil, domain.Forbidden()
		}

		if in.Deadline != nil && in.Deadline.Before(now) {
			return nil, domain.Invalid("deadline", "Плановый срок не может быть в прошлом")
		}

		return nil, t.Reopen(domain.Cycle{
			ID:             application.NewID(),
			OpenedAt:       now,
			Reason:         in.Reason,
			PlanningReason: in.PlanningReason,
			Deadline:       in.Deadline,
		}, p.UserID)
	})
}
