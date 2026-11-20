package notifications

import (
	"context"

	"bugtracker/notifications/internal/application/dto"
	"bugtracker/notifications/internal/application/ports"
	"bugtracker/notifications/internal/domain"

	"github.com/google/uuid"
)

type Receive struct{ Repository ports.Repository }

func (s Receive) Execute(ctx context.Context, in dto.Delivery) error {
	v := in.Notification
	for _, id := range []string{in.UserID, v.ID, v.TeamID, v.TicketID, v.EventID} {
		if _, err := uuid.Parse(id); err != nil {
			return domain.Invalid("event", "Некорректное событие")
		}
	}
	if v.CreatedAt.IsZero() || len(v.Message) > 10000 || v.Message == "" || len(v.Kind) > 100 || v.Kind == "" {
		return domain.Invalid("event", "Некорректное событие")
	}
	return s.Repository.Receive(ctx, in)
}
