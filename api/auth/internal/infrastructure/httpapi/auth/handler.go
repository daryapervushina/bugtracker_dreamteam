package auth

import "bugtracker/auth/internal/infrastructure/httpapi/transport"

type Handler struct {
	*transport.Context
}
