package transport

import (
	"context"
	"log/slog"
	"net/netip"

	"bugtracker/tracker/internal/application/usecases"
)

type Config struct {
	AuthRequestsPerMinute int
	Origins               []string
	CookieSecure          bool
	Context               context.Context
	Ready                 func(context.Context) error
	TrustedProxyCIDRs     []netip.Prefix
}

type Context struct {
	App    *usecases.Set
	Log    *slog.Logger
	Config Config
}
