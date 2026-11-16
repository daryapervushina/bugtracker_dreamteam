package identity

import (
	"context"
	"time"

	"bugtracker/auth/internal/application"
	"bugtracker/auth/internal/application/dto"
	"bugtracker/auth/internal/application/ports"
	"bugtracker/auth/internal/domain"
)

type SessionIssuer struct {
	*application.Runtime
	Security ports.Security
}

func (s *SessionIssuer) newAuth(ctx context.Context, r ports.Repositories, u domain.User, session domain.Session) (dto.AuthResult, error) {
	now := s.Now()

	raw, err := s.Security.NewRefresh()
	if err != nil {
		return dto.AuthResult{}, err
	}

	if err = r.Sessions.InsertRefresh(ctx, domain.RefreshToken{Hash: s.Security.HashRefresh(raw), SessionID: session.ID, ExpiresAt: session.ExpiresAt}); err != nil {
		return dto.AuthResult{}, err
	}

	exp := now.Add(10 * time.Minute)
	if exp.After(session.ExpiresAt) {
		exp = session.ExpiresAt
	}

	access, err := s.Security.IssueAccess(ports.Principal{UserID: u.ID, SessionID: session.ID}, now, exp)

	return dto.AuthResult{
		AccessToken:      access,
		TokenType:        "Bearer",
		ExpiresIn:        int(exp.Sub(now).Seconds()),
		User:             dto.UserView{ID: u.ID, Name: u.Name, Email: u.Email},
		RefreshToken:     raw,
		RefreshExpiresAt: session.ExpiresAt,
	}, err
}
