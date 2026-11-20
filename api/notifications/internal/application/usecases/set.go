package usecases

import (
	"context"

	"bugtracker/notifications/internal/application/notifications"
	"bugtracker/notifications/internal/application/ports"
)

type Authenticate struct{ Identity ports.Identity }

func (s Authenticate) Execute(ctx context.Context, token string) (ports.Principal, error) {
	return s.Identity.Authenticate(ctx, token)
}

type Set struct {
	Authenticate     Authenticate
	Notifications    notifications.List
	ReadNotification notifications.MarkRead
	Receive          notifications.Receive
}

func New(repository ports.Repository, identity ports.Identity, access ports.Access) *Set {
	return &Set{
		Authenticate:     Authenticate{Identity: identity},
		Notifications:    notifications.List{Repository: repository, Access: access},
		ReadNotification: notifications.MarkRead{Repository: repository, Access: access},
		Receive:          notifications.Receive{Repository: repository},
	}
}
