package application

import (
	"context"
	"errors"
	"net/mail"
	"strings"
	"time"

	"bugtracker/tracker/internal/application/ports"
	"bugtracker/tracker/internal/domain"
)

func NormalizeEmail(v string) (string, error) {
	v = strings.ToLower(strings.TrimSpace(v))
	a, e := mail.ParseAddress(v)
	if e != nil || a.Address != v || len(v) > 254 {
		return "", domain.Invalid("email", "Некорректная почта")
	}

	return v, nil
}

func Missing(err error) bool {
	var e *domain.Error
	return errors.As(err, &e) && e.Code == "not_found"
}

func Unauthorized() error {
	return domain.Fail("unauthorized", "Неверные учётные данные или сеанс завершён")
}

func Authenticated(ctx context.Context, r ports.Repositories, p ports.Principal, now time.Time) error {
	if p.UserID == "" || p.SessionID == "" || !now.Before(p.ExpiresAt) {
		return Unauthorized()
	}
	return nil
}
