package middleware

import "bugtracker/auth/internal/infrastructure/httpapi/transport"

type Stack struct {
	*transport.Context
	limits *rateLimits
}

func New(shared *transport.Context) *Stack {
	return &Stack{Context: shared, limits: &rateLimits{entries: map[string]rateEntry{}}}
}
