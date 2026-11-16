package identity

import (
	"context"

	"bugtracker/auth/internal/application"
	"bugtracker/auth/internal/application/dto"
	"bugtracker/auth/internal/application/ports"
)

type Refresh struct {
	*SessionIssuer
}

func (s Refresh) Execute(ctx context.Context, raw string) (dto.AuthResult, error) {
	var out dto.AuthResult

	if len(raw) < 32 || len(raw) > 256 {
		return out, application.Unauthorized()
	}

	hash := s.Security.HashRefresh(raw)

	var rejected bool

	err := s.Store.Do(ctx, func(r ports.Repositories) error {
		t, e := r.Sessions.Refresh(ctx, hash)
		if e != nil {
			if application.Missing(e) {
				return application.Unauthorized()
			}

			return e
		}

		session, e := r.Sessions.Session(ctx, t.SessionID, true)
		if e != nil {
			return e
		}

		now := s.Now()
		if !session.Active(now) || !now.Before(t.ExpiresAt) {
			return application.Unauthorized()
		}

		t, e = r.Sessions.Refresh(ctx, hash)
		if e != nil {
			return e
		}

		if t.UsedAt != nil {
			rejected = true

			if e = r.Sessions.RevokeSession(ctx, session.ID, now); e != nil {
				return e
			}

			return nil
		}

		if e = r.Sessions.UseRefresh(ctx, hash, now); e != nil {
			return e
		}

		u, e := r.Users.UserByID(ctx, session.UserID, false)
		if e != nil {
			return e
		}

		out, e = s.newAuth(ctx, r, u, session)

		return e
	})
	if err == nil && rejected {
		err = application.Unauthorized()
	}

	return out, err
}
