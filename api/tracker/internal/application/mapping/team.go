package mapping

import (
	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/domain"
)

func Roles(m domain.Membership) []string {
	r := []string{}

	if m.Tester {
		r = append(r, "TESTER")
	}

	if m.Developer {
		r = append(r, "DEVELOPER")
	}

	return r
}

func ToTeamView(t domain.Team, m domain.Membership) dto.TeamView {
	return dto.TeamView{
		ID:        t.ID,
		Name:      t.Name,
		TimeZone:  t.TimeZone,
		Archived:  t.Archived,
		Revision:  t.Revision,
		CreatedAt: t.CreatedAt,
		Roles:     Roles(m),
		IsOwner:   m.Owner,
	}
}
