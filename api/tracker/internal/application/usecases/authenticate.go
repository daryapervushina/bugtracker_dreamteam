package usecases

import (
	"context"

	"bugtracker/tracker/internal/application/ports"
)

type Authenticate struct{ Identity ports.Identity }

func (s Authenticate) Execute(ctx context.Context, token string) (ports.Principal, error) {
	return s.Identity.Authenticate(ctx, token)
}
