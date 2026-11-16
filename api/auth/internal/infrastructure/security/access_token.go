package security

import (
	"fmt"
	"time"

	"bugtracker/auth/internal/application/ports"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type claims struct {
	SessionID string `json:"sid"`
	jwt.RegisteredClaims
}

func (s *Security) IssueAccess(p ports.Principal, now, exp time.Time) (string, error) {
	c := claims{
		SessionID: p.SessionID,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "bugtracker",
			Audience:  jwt.ClaimStrings{"bugtracker-api"},
			Subject:   p.UserID,
			ID:        uuid.NewString(),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(exp),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(s.key)
}

func (s *Security) ParseAccess(raw string, now time.Time) (ports.Principal, error) {
	var c claims

	t, e := jwt.ParseWithClaims(raw, &c, func(t *jwt.Token) (any, error) {
		return s.key, nil
	}, jwt.WithValidMethods([]string{"HS256"}), jwt.WithIssuer("bugtracker"), jwt.WithAudience("bugtracker-api"), jwt.WithExpirationRequired(), jwt.WithIssuedAt(), jwt.WithTimeFunc(func() time.Time {
		return now
	}))
	if e != nil {
		return ports.Principal{}, e
	}

	if !t.Valid {
		return ports.Principal{}, fmt.Errorf("invalid token")
	}

	if _, e = uuid.Parse(c.Subject); e != nil {
		return ports.Principal{}, e
	}

	if _, e = uuid.Parse(c.SessionID); e != nil {
		return ports.Principal{}, e
	}

	return ports.Principal{UserID: c.Subject, SessionID: c.SessionID, ExpiresAt: c.ExpiresAt.Time}, nil
}
