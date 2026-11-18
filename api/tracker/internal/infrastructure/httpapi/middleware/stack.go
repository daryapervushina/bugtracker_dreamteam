package middleware

import "bugtracker/tracker/internal/infrastructure/httpapi/transport"

type Stack struct {
	*transport.Context
}

func New(shared *transport.Context) *Stack {
	return &Stack{Context: shared}
}
