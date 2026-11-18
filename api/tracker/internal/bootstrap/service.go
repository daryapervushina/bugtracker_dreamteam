package bootstrap

import (
	"context"
	"log/slog"
	"time"

	"bugtracker/tracker/internal/application"
	"bugtracker/tracker/internal/application/files"
	delivery "bugtracker/tracker/internal/application/notifications"
	"bugtracker/tracker/internal/application/usecases"
	"bugtracker/tracker/internal/infrastructure/config"
	"bugtracker/tracker/internal/infrastructure/httpapi"
	"bugtracker/tracker/internal/infrastructure/httpapi/transport"
	"bugtracker/tracker/internal/infrastructure/httpclient"
	"bugtracker/tracker/internal/infrastructure/identity"
	"bugtracker/tracker/internal/infrastructure/notifications"
	"bugtracker/tracker/internal/infrastructure/objectstorage"
	"bugtracker/tracker/internal/infrastructure/postgres"
	"bugtracker/tracker/internal/infrastructure/postgres/events"
	"bugtracker/tracker/internal/infrastructure/server"

	"github.com/jackc/pgx/v5/pgxpool"
)

type worker struct {
	cleanup  files.Cleanup
	delivery delivery.Deliver
	log      *slog.Logger
	poll     time.Duration
}

func Build(ctx context.Context, pool *pgxpool.Pool, cfg config.Config, log *slog.Logger) (server.Application, error) {
	auth := &identity.Client{RPC: httpclient.New(cfg.AuthURL, cfg.TrackerAuthKey, cfg.ClientTimeout)}
	objects := objectstorage.New(cfg.S3Endpoint, cfg.S3Region, cfg.S3Bucket, cfg.S3AccessKey, cfg.S3SecretKey)
	app := usecases.New(&application.Runtime{Store: &postgres.Store{Pool: pool, Identity: auth}}, auth, objects)
	ready := func(ctx context.Context) error {
		var name string
		if err := pool.QueryRow(ctx, "SELECT 'outbox'::regclass::text").Scan(&name); err != nil {
			return err
		}
		return objects.Ready(ctx)
	}
	sender := &notifications.Client{RPC: httpclient.New(cfg.NotificationsURL, cfg.TrackerNotificationsKey, cfg.ClientTimeout)}
	background := &worker{
		cleanup:  app.CleanupUploads,
		delivery: delivery.Deliver{Queue: &events.Queue{Pool: pool, RetryMax: cfg.OutboxRetryMax}, Sender: sender},
		log:      log,
		poll:     cfg.OutboxPoll,
	}

	return server.Application{
		Public:  httpapi.New(app, log, transport.Config{Context: ctx, Origins: cfg.Origins, TrustedProxyCIDRs: cfg.TrustedProxyCIDRs, Ready: ready}),
		Private: httpapi.Private(app, cfg.NotificationsTrackerKey, log),
		Work:    background.run,
	}, nil
}

func (w *worker) run(ctx context.Context) {
	cleanup := time.NewTicker(time.Minute)
	defer cleanup.Stop()
	timer := time.NewTimer(0)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-cleanup.C:
			if err := w.cleanup.Execute(ctx); err != nil && ctx.Err() == nil {
				w.log.Error("upload cleanup failed", "error", err)
			}
		case <-timer.C:
			sent, err := w.delivery.Execute(ctx)
			if err != nil && ctx.Err() == nil {
				w.log.Warn("outbox delivery failed", "error", err)
			}
			delay := w.poll
			if sent {
				delay = 0
			}
			timer.Reset(delay)
		}
	}
}
