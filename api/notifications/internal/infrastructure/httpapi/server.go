package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"bugtracker/notifications/internal/application/usecases"
	"bugtracker/notifications/internal/domain"
	stack "bugtracker/notifications/internal/infrastructure/httpapi/middleware"
	"bugtracker/notifications/internal/infrastructure/httpapi/notifications"
	"bugtracker/notifications/internal/infrastructure/httpapi/transport"
	"bugtracker/notifications/internal/infrastructure/realtime"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func New(app *usecases.Set, hub *realtime.Hub, log *slog.Logger, cfg transport.Config) http.Handler {
	if cfg.Context == nil {
		cfg.Context = context.Background()
	}
	if cfg.Heartbeat == 0 {
		cfg.Heartbeat = 15 * time.Second
	}
	shared := &transport.Context{App: app, Hub: hub, Log: log, Config: cfg}
	s := stack.New(shared)
	h := &notifications.Handler{Context: shared}
	r := chi.NewRouter()
	r.Use(middleware.RequestID, s.Logging, s.Recover, s.CORS, s.Deadline)
	r.Get("/livez", func(w http.ResponseWriter, r *http.Request) {
		shared.Reply(w, r, 200, map[string]string{"status": "ok"}, nil)
	})
	r.Get("/readyz", func(w http.ResponseWriter, r *http.Request) {
		err := cfg.Ready(r.Context())
		if err != nil {
			err = &domain.Error{Code: "not_ready", Message: "Сервис не готов", Cause: err}
		}
		shared.Reply(w, r, 200, map[string]string{"status": "ready"}, err)
	})
	r.Route("/api/v1/teams/{teamID}", func(r chi.Router) { r.Use(s.Auth); h.Routes(r) })
	return r
}
