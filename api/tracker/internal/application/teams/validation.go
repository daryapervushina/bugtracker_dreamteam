package teams

import (
	"time"

	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/domain"
)

func validateTeam(i *dto.TeamInput) error {
	var err error
	i.Name, err = domain.Text(i.Name, "name", 200, true)
	if err != nil {
		return err
	}

	if i.TimeZone == "" {
		i.TimeZone = "UTC"
	}

	if _, err = time.LoadLocation(i.TimeZone); err != nil || i.TimeZone == "Local" {
		return domain.Invalid("time_zone", "Нужен часовой пояс IANA")
	}

	return nil
}

func membership(i dto.MemberInput, team, user string) (domain.Membership, error) {
	m := domain.Membership{TeamID: team, UserID: user, Active: true, Owner: i.IsOwner}
	seen := map[string]bool{}
	for _, role := range i.Roles {
		if seen[role] {
			return m, domain.Invalid("roles", "Роли не должны повторяться")
		}

		seen[role] = true

		switch role {
		case "TESTER":
			m.Tester = true
		case "DEVELOPER":
			m.Developer = true
		default:
			return m, domain.Invalid("roles", "Неизвестная роль")
		}
	}

	return m, m.Validate()
}
