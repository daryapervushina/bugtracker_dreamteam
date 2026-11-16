package identity

import (
	"context"
	"time"

	"bugtracker/auth/internal/application"
	"bugtracker/auth/internal/application/dto"
	"bugtracker/auth/internal/application/ports"
	"bugtracker/auth/internal/domain"
)

type Login struct {
	*SessionIssuer
}

func (s Login) Execute(ctx context.Context, email, password string) (dto.AuthResult, error) {
	var out dto.AuthResult

	email, err := application.NormalizeEmail(email)
	if err != nil {
		return out, application.Unauthorized()
	}

	u, err := s.Store.Read().Users.UserByEmail(ctx, email, false)
	if err != nil {
		if application.Missing(err) {
			s.Security.CheckPassword("", password)
			return out, application.Unauthorized()
		}

		return out, err
	}

	if !s.Security.CheckPassword(u.PasswordHash, password) {
		return out, application.Unauthorized()
	}

	err = s.Store.Do(ctx, func(r ports.Repositories) error {
		latest, e := r.Users.UserByID(ctx, u.ID, true)
		if e != nil {
			return e
		}

		if latest.PasswordHash != u.PasswordHash {
			return application.Unauthorized()
		}

		session := domain.Session{ID: application.NewID(), UserID: u.ID, ExpiresAt: s.Now().Add(30 * 24 * time.Hour)}
		if e = r.Sessions.InsertSession(ctx, session); e != nil {
			return e
		}

		out, e = s.newAuth(ctx, r, latest, session)

		return e
	})

	return out, err
}
