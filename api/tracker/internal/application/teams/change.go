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

type commandData struct {
	Action, TargetID string
	Revision         int64
	Team             dto.TeamInput
	Member           dto.MemberInput
}

type teamChange func(ports.Repositories, *domain.Team, domain.Membership) (string, bool, error)

func change(s *application.Runtime, ctx context.Context, p ports.Principal, teamID, key string, c commandData, manage, writable bool, apply teamChange) (dto.MutationResult, error) {
	return s.Mutate(ctx, p, teamID, key, "team."+c.Action, c, true, func(r ports.Repositories, t *domain.Team, m domain.Membership) (any, error) {
		if err := domain.CheckRevision(t.Revision, c.Revision); err != nil {
			return nil, err
		}

		if manage && !m.CanManage() {
			return nil, domain.Forbidden()
		}

		if writable {
			if err := t.Writable(); err != nil {
				return nil, err
			}
		}

		target, left, err := apply(r, t, m)
		if err != nil {
			return nil, err
		}

		oldRevision := t.Revision
		t.Revision++

		if err = r.Teams.SaveTeam(ctx, *t, oldRevision); err != nil {
			return nil, err
		}

		data, err := json.Marshal(c)
		if err != nil {
			return nil, err
		}

		if err = r.Teams.AppendTeamEvent(ctx, application.NewID(), t.ID, p.UserID, "team."+c.Action, data, s.Now()); err != nil {
			return nil, err
		}

		if err = r.Events.Signal(ctx, ports.Signal{Kind: "access_changed", TeamID: t.ID, UserID: target}); err != nil {
			return nil, err
		}

		if left {
			return map[string]bool{"left": true}, nil
		}

		latest, err := r.Teams.Membership(ctx, t.ID, p.UserID)
		if err != nil {
			return nil, err
		}

		return mapping.ToTeamView(*t, latest), nil
	})
}
