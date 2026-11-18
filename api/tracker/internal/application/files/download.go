package files

import (
	"context"
	"io"

	"bugtracker/tracker/internal/application"
	"bugtracker/tracker/internal/application/ports"
	"bugtracker/tracker/internal/domain"
)

type Download struct {
	*application.Runtime
	Objects ports.ObjectStorage
}

func (s Download) Execute(ctx context.Context, p ports.Principal, team, ticket, id string) (ports.Upload, io.ReadCloser, error) {
	var u ports.Upload

	err := s.ReadTeam(ctx, p, team, func(r ports.Repositories, _ domain.Team, _ domain.Membership) error {
		if e := application.ValidID(ticket, "ticket_id"); e != nil {
			return e
		}

		if e := application.ValidID(id, "attachment_id"); e != nil {
			return e
		}

		var e error
		u, e = r.Files.Upload(ctx, team, id, false)
		if e != nil {
			return e
		}

		linked, e := r.Files.LinkedTicket(ctx, id)
		if e != nil {
			return e
		}

		if linked != ticket || u.Status != "ATTACHED" {
			return domain.NotFound()
		}

		return nil
	})
	if err != nil {
		return u, nil, err
	}

	body, err := s.Objects.Get(ctx, u.StorageKey)

	return u, body, err
}
