package tickets

import (
	"context"
	"time"

	"bugtracker/tracker/internal/application"
	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/application/ports"
	"bugtracker/tracker/internal/domain"
)

type RecordRelease struct {
	*application.Runtime
}

func (s RecordRelease) Execute(ctx context.Context, p ports.Principal, team, id, key string, revision int64, cycleID string, in dto.ReleaseInput) (dto.MutationResult, error) {
	c := commandData{Action: "release", Revision: revision, CycleID: cycleID, Release: in}
	return change(s.Runtime, ctx, p, team, id, key, c, func(r ports.Repositories, tenant domain.Team, m domain.Membership, t *domain.Ticket, now time.Time) (func() error, error) {
		if !m.CanDevelop() {
			return nil, domain.Forbidden()
		}

		if !in.Published {
			return nil, domain.Invalid("published", "Подтвердите фактическую публикацию")
		}

		loc, err := time.LoadLocation(tenant.TimeZone)
		if err != nil {
			return nil, err
		}

		err = t.RecordRelease(cycleID, domain.Release{
			Version:       in.Version,
			PublishedDate: in.PublishedDate,
			URL:           in.URL,
			RecordedBy:    p.UserID,
			RecordedAt:    now,
		}, now.In(loc).Format(time.DateOnly))
		if err != nil {
			return nil, err
		}

		return func() error {
			return r.Tickets.InsertRelease(ctx, t.Cycle.ID, *t.Release)
		}, nil
	})
}
