package ports

import (
	"context"

	"bugtracker/tracker/internal/application/dto"
)

type DeliveryQueue interface {
	Dispatch(context.Context, func(context.Context, dto.Delivery) error) (bool, error)
}
type NotificationSender interface {
	Send(context.Context, dto.Delivery) error
}
