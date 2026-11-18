package teams

import (
	"context"
	"encoding/json"

	"bugtracker/tracker/internal/application"
	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/application/mapping"
	"bugtracker/tracker/internal/application/ports"
	"bugtracker/tracker/internal/domain"
)

type Create struct {
	*application.Runtime
}

func (s Create) Execute(ctx context.Context, p ports.Principal, key string, in dto.TeamInput) (dto.MutationResult, error) {
	return s.Mutate(ctx, p, "", key, "team.create", in, false, func(r ports.Repositories, _ *domain.Team, _ domain.Membership) (any, error) {
		if err := validateTeam(&in); err != nil {
			return nil, err
		}

		t := domain.Team{ID: application.NewID(), Name: in.Name, TimeZone: in.TimeZone, CreatedAt: s.Now()}
		m := domain.Membership{TeamID: t.ID, UserID: p.UserID, Active: true, Tester: true, Developer: true, Owner: true}

		if err := r.Teams.InsertTeam(ctx, t); err != nil {
			return nil, err
		}

		if err := r.Teams.PutMembership(ctx, m); err != nil {
			return nil, err
		}

		data, _ := json.Marshal(in)
		if err := r.Teams.AppendTeamEvent(ctx, application.NewID(), t.ID, p.UserID, "team.created", data, s.Now()); err != nil {
			return nil, err
		}

		return mapping.ToTeamView(t, m), nil
	})
}
