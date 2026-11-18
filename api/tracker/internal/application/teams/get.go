package teams

import (
	"context"

	"bugtracker/tracker/internal/application"
	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/application/mapping"
	"bugtracker/tracker/internal/application/ports"
)

type Get struct {
	*application.Runtime
}

func (s Get) Execute(ctx context.Context, p ports.Principal, id string) (dto.TeamView, error) {
	t, m, e := application.Access(ctx, s.Store.Read(), p, id, "", s.Now())
	return mapping.ToTeamView(t, m), e
}
