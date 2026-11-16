package identity

import (
	"context"

	"bugtracker/auth/internal/application/ports"
)

type Logout struct {
	*SessionIssuer
}

func (s Logout) Execute(ctx context.Context, p ports.Principal) error {
	return s.Store.Do(ctx, func(r ports.Repositories) error {
		if err := r.Sessions.RevokeSession(ctx, p.SessionID, s.Now()); err != nil {
			return err
		}

		return nil
	})
}
