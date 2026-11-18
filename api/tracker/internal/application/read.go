package application

import (
	"context"

	"bugtracker/tracker/internal/application/ports"
	"bugtracker/tracker/internal/domain"
)

func (s *Runtime) ReadTeam(ctx context.Context, p ports.Principal, team string, fn func(ports.Repositories, domain.Team, domain.Membership) error) error {
	return s.Store.Do(ctx, func(r ports.Repositories) error {
		t, m, err := Access(ctx, r, p, team, "SHARE", s.Now())
		if err != nil {
			return err
		}

		return fn(r, t, m)
	})
}
