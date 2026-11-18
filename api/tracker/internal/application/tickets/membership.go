package tickets

import (
	"context"

	"bugtracker/tracker/internal/application"
	"bugtracker/tracker/internal/application/ports"
	"bugtracker/tracker/internal/domain"
)

func targetMember(ctx context.Context, r ports.Repositories, team, user string, tester bool) error {
	if err := application.ValidID(user, "user_id"); err != nil {
		return err
	}

	m, err := r.Teams.Membership(ctx, team, user)
	if err != nil {
		if application.Missing(err) {
			return domain.Invalid("user_id", "Участник недоступен")
		}

		return err
	}

	if tester && !m.CanTest() || !tester && !m.CanDevelop() {
		return domain.Invalid("user_id", "У участника нет необходимой активной роли")
	}

	return nil
}
