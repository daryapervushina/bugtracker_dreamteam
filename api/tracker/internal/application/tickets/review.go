package tickets

import (
	"context"
	"time"

	"bugtracker/tracker/internal/application"
	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/application/ports"
	"bugtracker/tracker/internal/domain"
)

type Review struct {
	*application.Runtime
}

func (s Review) Execute(ctx context.Context, p ports.Principal, team, id, key string, revision int64, attemptID string, in dto.ReviewInput) (dto.MutationResult, error) {
	c := commandData{Action: "review", Revision: revision, AttemptID: attemptID, Review: in}
	return change(s.Runtime, ctx, p, team, id, key, c, func(r ports.Repositories, tenant domain.Team, m domain.Membership, t *domain.Ticket, now time.Time) (func() error, error) {
		if !m.CanTest() {
			return nil, domain.Forbidden()
		}

		review := domain.Review{Result: in.Result, Reason: in.Reason, AuthorID: p.UserID, RecordedAt: now}
		if err := t.RecordReview(attemptID, review); err != nil {
			return nil, err
		}

		return func() error {
			return r.Tickets.InsertReview(ctx, attemptID, *t.LatestAttempt.Review)
		}, nil
	})
}
