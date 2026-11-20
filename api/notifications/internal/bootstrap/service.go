package bootstrap

import (
	"context"
	"log/slog"

	"bugtracker/notifications/internal/application/usecases"
	"bugtracker/notifications/internal/infrastructure/config"
	"bugtracker/notifications/internal/infrastructure/httpapi"
	"bugtracker/notifications/internal/infrastructure/httpapi/transport"
	"bugtracker/notifications/internal/infrastructure/httpclient"
	"bugtracker/notifications/internal/infrastructure/identity"
	"bugtracker/notifications/internal/infrastructure/postgres/events"
	"bugtracker/notifications/internal/infrastructure/realtime"
	"bugtracker/notifications/internal/infrastructure/server"
	"bugtracker/notifications/internal/infrastructure/tracker"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Build(ctx context.Context, pool *pgxpool.Pool, cfg config.Config, log *slog.Logger) (server.Application, error) {
	auth := &identity.Client{RPC: httpclient.New(cfg.AuthURL, cfg.NotificationsAuthKey, cfg.ClientTimeout)}
	access := &tracker.Client{RPC: httpclient.New(cfg.TrackerURL, cfg.NotificationsTrackerKey, cfg.ClientTimeout)}
	repo := &events.Inbox{Repository: events.New(pool), Pool: pool}
	app := usecases.New(repo, auth, access)
	hub := realtime.New()
	ready := func(ctx context.Context) error {
		var name string
		return pool.QueryRow(ctx, "SELECT 'inbox'::regclass::text").Scan(&name)
	}
	return server.Application{
		Public: httpapi.New(app, hub, log, transport.Config{
			Context:           ctx,
			Heartbeat:         cfg.Heartbeat,
			Origins:           cfg.Origins,
			TrustedProxyCIDRs: cfg.TrustedProxyCIDRs,
			Ready:             ready,
		}),
		Private: httpapi.Private(app, cfg.TrackerNotificationsKey, log),
		Work:    func(ctx context.Context) { hub.Run(ctx, pool, log) },
	}, nil
}
