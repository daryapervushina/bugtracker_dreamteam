package identity

import (
	"context"
	"time"

	"bugtracker/auth/internal/application"
	"bugtracker/auth/internal/application/dto"
	"bugtracker/auth/internal/application/ports"
	"bugtracker/auth/internal/domain"
)

type Register struct {
	*SessionIssuer
}

func (s Register) Execute(ctx context.Context, name, email, password string) (dto.AuthResult, error) {
	var out dto.AuthResult
	var err error
	name, err = domain.Text(name, "name", 200, true)
	if err != nil {
		return out, err
	}

	email, err = application.NormalizeEmail(email)
	if err != nil {
		return out, err
	}

	if err = validatePassword(password); err != nil {
		return out, err
	}

	hash, err := s.Security.HashPassword(password)
	if err != nil {
		return out, err
	}

	now := s.Now()
	u := domain.User{ID: application.NewID(), Name: name, Email: email, PasswordHash: hash, CreatedAt: now}
	err = s.Store.Do(ctx, func(r ports.Repositories) error {
		if e := r.Users.InsertUser(ctx, u); e != nil {
			return e
		}

		session := domain.Session{ID: application.NewID(), UserID: u.ID, ExpiresAt: now.Add(30 * 24 * time.Hour)}
		if e := r.Sessions.InsertSession(ctx, session); e != nil {
			return e
		}

		var e error
		out, e = s.newAuth(ctx, r, u, session)

		return e
	})

	return out, err
}
