package application

import (
	"context"
	"strings"
	"time"

	"bugtracker/tracker/internal/application/ports"
	"bugtracker/tracker/internal/domain"

	"github.com/google/uuid"
)

func Access(ctx context.Context, r ports.Repositories, p ports.Principal, teamID, lock string, now time.Time) (domain.Team, domain.Membership, error) {
	if err := Authenticated(ctx, r, p, now); err != nil {
		return domain.Team{}, domain.Membership{}, err
	}

	if err := ValidID(teamID, "team_id"); err != nil {
		return domain.Team{}, domain.Membership{}, err
	}

	t, err := r.Teams.Team(ctx, teamID, lock)
	if err != nil {
		return t, domain.Membership{}, err
	}

	m, err := r.Teams.Membership(ctx, teamID, p.UserID)
	if err != nil {
		return t, m, err
	}

	if !m.Active {
		return t, m, domain.NotFound()
	}

	return t, m, nil
}

func ValidID(id, field string) error {
	parsed, err := uuid.Parse(id)
	if err != nil || !strings.EqualFold(parsed.String(), id) {
		return domain.Invalid(field, "Нужен UUID")
	}

	return nil
}

func NewID() string {
	return uuid.NewString()
}
