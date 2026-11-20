package notifications

import "bugtracker/notifications/internal/infrastructure/httpapi/transport"

type Handler struct {
	*transport.Context
}
