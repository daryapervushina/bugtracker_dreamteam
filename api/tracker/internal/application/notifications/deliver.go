package notifications

import (
	"context"

	"bugtracker/tracker/internal/application/ports"
)

type Deliver struct {
	Queue  ports.DeliveryQueue
	Sender ports.NotificationSender
}

func (s Deliver) Execute(ctx context.Context) (bool, error) {
	return s.Queue.Dispatch(ctx, s.Sender.Send)
}
