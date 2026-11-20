package middleware

import "bugtracker/notifications/internal/infrastructure/httpapi/transport"

type Stack struct {
	*transport.Context
}

func New(shared *transport.Context) *Stack {
	return &Stack{Context: shared}
}
