package bootstrap

import (
	"context"
	"log/slog"

	"bugtracker/auth/internal/application"
	"bugtracker/auth/internal/application/usecases"
	"bugtracker/auth/internal/infrastructure/config"
	"bugtracker/auth/internal/infrastructure/httpapi"
	"bugtracker/auth/internal/infrastructure/httpapi/transport"
	"bugtracker/auth/internal/infrastructure/postgres"
	"bugtracker/auth/internal/infrastructure/security"
	"bugtracker/auth/internal/infrastructure/server"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Build(ctx context.Context, pool *pgxpool.Pool, cfg config.Config, log *slog.Logger) (server.Application, error) {
	sec, err := security.New(cfg.JWTSecret)
	if err != nil {
		return server.Application{}, err
	}
	app := usecases.New(&application.Runtime{Store: &postgres.Store{Pool: pool}}, sec)
	ready := func(ctx context.Context) error {
		var name string
		return pool.QueryRow(ctx, "SELECT 'sessions'::regclass::text").Scan(&name)
	}
	return server.Application{
		Public: httpapi.New(app, log, transport.Config{
			Context:               ctx,
			Origins:               cfg.Origins,
			CookieSecure:          cfg.CookieSecure,
			AuthRequestsPerMinute: cfg.AuthRequestsPerMinute,
			TrustedProxyCIDRs:     cfg.TrustedProxyCIDRs,
			Ready:                 ready,
		}),
		Private: httpapi.Private(app, cfg.TrackerAuthKey, cfg.NotificationsAuthKey, log),
	}, nil
}
