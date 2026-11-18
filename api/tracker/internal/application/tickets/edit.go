package tickets

import (
	"context"
	"time"

	"bugtracker/tracker/internal/application"
	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/application/ports"
	"bugtracker/tracker/internal/domain"
)

type Edit struct {
	*application.Runtime
}

func (s Edit) Execute(ctx context.Context, p ports.Principal, team, id, key string, revision int64, in dto.TicketInput) (dto.MutationResult, error) {
	c := commandData{Action: "edit", Revision: revision, Data: in}
	return change(s.Runtime, ctx, p, team, id, key, c, func(r ports.Repositories, tenant domain.Team, m domain.Membership, t *domain.Ticket, now time.Time) (func() error, error) {
		if !m.CanTest() {
			return nil, domain.Forbidden()
		}

		if err := t.Edit(in.Domain()); err != nil {
			return nil, err
		}

		return func() error {
			return attach(s.Runtime, ctx, r, p, *t, t.Data.AttachmentIDs)
		}, nil
	})
}
