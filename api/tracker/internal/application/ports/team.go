package ports

import (
	"context"
	"encoding/json"
	"time"

	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/domain"
)

type MemberRecord struct {
	Membership domain.Membership
}

type TeamRepository interface {
	InsertTeam(context.Context, domain.Team) error
	Team(context.Context, string, string) (domain.Team, error)
	SaveTeam(context.Context, domain.Team, int64) error
	Membership(context.Context, string, string) (domain.Membership, error)
	PutMembership(context.Context, domain.Membership) error
	Members(context.Context, string) ([]MemberRecord, error)
	TeamsForUser(context.Context, string) ([]dto.TeamView, error)
	OwnerCount(context.Context, string) (int, error)
	AppendTeamEvent(context.Context, string, string, string, string, json.RawMessage, time.Time) error
}
