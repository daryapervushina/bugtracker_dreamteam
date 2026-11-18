package projects

import "bugtracker/tracker/internal/infrastructure/httpapi/transport"

type Handler struct {
	*transport.Context
}
