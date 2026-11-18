package tickets

import (
	"context"
	"time"

	"bugtracker/tracker/internal/application"
	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/application/ports"
	"bugtracker/tracker/internal/domain"
)

type Submit struct {
	*application.Runtime
}

func (s Submit) Execute(ctx context.Context, p ports.Principal, team, id, key string, revision int64, in dto.FixInput) (dto.MutationResult, error) {
	c := commandData{Action: "submit", Revision: revision, Fix: in}
	return change(s.Runtime, ctx, p, team, id, key, c, func(r ports.Repositories, tenant domain.Team, m domain.Membership, t *domain.Ticket, now time.Time) (func() error, error) {
		if !m.CanDevelop() {
			return nil, domain.Forbidden()
		}

		a := domain.Attempt{
			ID:          application.NewID(),
			AuthorID:    p.UserID,
			SubmittedAt: now,
			Build:       in.Build,
			Tag:         in.Tag,
			Comment:     in.Comment,
		}
		for _, l := range in.Links {
			a.Links = append(a.Links, domain.ChangeLink{Kind: l.Kind, URL: l.URL})
		}

		if err := t.Submit(a); err != nil {
			return nil, err
		}

		return func() error {
			return r.Tickets.InsertAttempt(ctx, team, *t.LatestAttempt)
		}, nil
	})
}
