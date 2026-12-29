package identity

import (
	"context"

	"bugtracker/auth/internal/application"
	"bugtracker/auth/internal/application/ports"
	"bugtracker/auth/internal/domain"
)

type ChangePassword struct {
	*SessionIssuer
}

func (s ChangePassword) Execute(ctx context.Context, p ports.Principal, current, next string) error {
	if err := validatePassword(next); err != nil {
		return err
	}

	u, err := s.Store.Read().Users.UserByID(ctx, p.UserID, false)
	if err != nil {
		return err
	}

	if !s.Security.CheckPassword(u.PasswordHash, current) {
		return domain.Invalid("current_password", "Неверный текущий пароль")
	}

	hash, err := s.Security.HashPassword(next)
	if err != nil {
		return err
	}

	return s.Store.Do(ctx, func(r ports.Repositories) error {
		if e := application.Authenticated(ctx, r, p, s.Now()); e != nil {
			return e
		}

		latest, e := r.Users.UserByID(ctx, p.UserID, true)
		if e != nil {
			return e
		}

		if latest.PasswordHash != u.PasswordHash {
			return application.Unauthorized()
		}

		if e = r.Users.UpdatePassword(ctx, p.UserID, hash); e != nil {
			return e
		}

		if e = r.Sessions.RevokeUserSessions(ctx, p.UserID, s.Now()); e != nil {
			return e
		}

		return nil
	})
}
