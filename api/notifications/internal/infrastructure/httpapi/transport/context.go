package transport

import (
	"context"
	"log/slog"
	"net/netip"
	"time"

	"bugtracker/notifications/internal/application/usecases"
	"bugtracker/notifications/internal/infrastructure/realtime"
)

type Config struct {
	Heartbeat             time.Duration
	AuthRequestsPerMinute int
	Origins               []string
	CookieSecure          bool
	Context               context.Context
	Ready                 func(context.Context) error
	TrustedProxyCIDRs     []netip.Prefix
}

type Context struct {
	Hub    *realtime.Hub
	App    *usecases.Set
	Log    *slog.Logger
	Config Config
}
