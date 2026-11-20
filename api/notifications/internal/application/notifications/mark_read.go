package notifications

import (
	"context"
	"time"

	"bugtracker/notifications/internal/application/ports"
	"bugtracker/notifications/internal/domain"

	"github.com/google/uuid"
)

type MarkRead struct {
	Repository ports.Repository
	Access     ports.Access
}

func (s MarkRead) Execute(ctx context.Context, p ports.Principal, team, id string) error {
	if _, err := uuid.Parse(id); err != nil {
		return domain.Invalid("notification_id", "Некорректный идентификатор")
	}
	if err := s.Access.Authorize(ctx, p, team); err != nil {
		return err
	}
	return s.Repository.MarkRead(ctx, team, p.UserID, id, time.Now().UTC())
}
