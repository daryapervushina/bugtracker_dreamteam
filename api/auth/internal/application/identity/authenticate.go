package identity

import (
	"context"

	"bugtracker/auth/internal/application"
	"bugtracker/auth/internal/application/ports"
)

type Authenticate struct {
	*SessionIssuer
}

func (s Authenticate) Execute(ctx context.Context, accessToken string) (ports.Principal, error) {
	p, err := s.Security.ParseAccess(accessToken, s.Now())
	if err != nil {
		return ports.Principal{}, application.Unauthorized()
	}

	return p, application.Authenticated(ctx, s.Store.Read(), p, s.Now())
}
