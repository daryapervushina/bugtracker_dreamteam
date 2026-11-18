package tickets

import (
	"context"
	"time"

	"bugtracker/tracker/internal/application"
	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/application/ports"
	"bugtracker/tracker/internal/domain"
)

type ChangeReviewer struct {
	*application.Runtime
}

func (s ChangeReviewer) Execute(ctx context.Context, p ports.Principal, team, id, key string, revision int64, target *string) (dto.MutationResult, error) {
	c := commandData{Action: "reviewer", Revision: revision, TargetID: target}
	return change(s.Runtime, ctx, p, team, id, key, c, func(r ports.Repositories, tenant domain.Team, m domain.Membership, t *domain.Ticket, now time.Time) (func() error, error) {
		if !m.CanTest() {
			return nil, domain.Forbidden()
		}

		if target == nil {
			return nil, domain.Invalid("reviewer_id", "Нужен проверяющий")
		}

		if err := targetMember(ctx, r, team, *target, true); err != nil {
			return nil, err
		}

		t.ReviewerID = *target

		return nil, nil
	})
}
