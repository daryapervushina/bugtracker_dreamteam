package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"bugtracker/auth/internal/application/usecases"
	"bugtracker/auth/internal/domain"
	"bugtracker/auth/internal/infrastructure/httpapi/auth"
	stack "bugtracker/auth/internal/infrastructure/httpapi/middleware"
	"bugtracker/auth/internal/infrastructure/httpapi/transport"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func New(app *usecases.Set, log *slog.Logger, cfg transport.Config) http.Handler {
	shared := &transport.Context{App: app, Log: log, Config: cfg}
	s := stack.New(shared)
	h := &auth.Handler{Context: shared}
	r := chi.NewRouter()
	r.Use(middleware.RequestID, s.Logging, s.Recover, s.CORS, s.Deadline)
	r.Get("/livez", func(w http.ResponseWriter, r *http.Request) {
		shared.Reply(w, r, 200, map[string]string{"status": "ok"}, nil)
	})
	r.Get("/readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		err := cfg.Ready(ctx)
		if err != nil {
			err = &domain.Error{Code: "not_ready", Message: "Сервис не готов", Cause: err}
		}
		shared.Reply(w, r, 200, map[string]string{"status": "ready"}, err)
	})
	r.Route("/api/v1", func(r chi.Router) {
		h.PublicRoutes(r, s.LimitAuth)
		r.Group(func(r chi.Router) {
			r.Use(s.Auth)
			r.Post("/auth/logout", h.Logout)
			r.Post("/me/password", h.Password)
		})
	})
	return r
}
