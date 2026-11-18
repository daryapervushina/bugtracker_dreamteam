package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"bugtracker/tracker/internal/application/usecases"
	"bugtracker/tracker/internal/domain"
	"bugtracker/tracker/internal/infrastructure/httpapi/files"
	httpmiddleware "bugtracker/tracker/internal/infrastructure/httpapi/middleware"
	"bugtracker/tracker/internal/infrastructure/httpapi/projects"
	"bugtracker/tracker/internal/infrastructure/httpapi/teams"
	"bugtracker/tracker/internal/infrastructure/httpapi/tickets"
	"bugtracker/tracker/internal/infrastructure/httpapi/transport"
	"bugtracker/tracker/internal/infrastructure/openapi"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Config = transport.Config

func New(app *usecases.Set, log *slog.Logger, cfg Config) http.Handler {
	if cfg.Context == nil {
		cfg.Context = context.Background()
	}

	if cfg.Ready == nil {
		cfg.Ready = app.UploadFile.Objects.Ready
	}

	shared := &transport.Context{App: app, Log: log, Config: cfg}
	stack := httpmiddleware.New(shared)
	teamsHandler := &teams.Handler{Context: shared}
	projectsHandler := &projects.Handler{Context: shared}
	ticketsHandler := &tickets.Handler{Context: shared}
	filesHandler := &files.Handler{Context: shared}

	r := chi.NewRouter()
	r.Use(middleware.RequestID, stack.Logging, stack.Recover, stack.CORS, stack.Deadline)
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
	r.Get("/openapi.yaml", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/yaml")
		_, _ = w.Write(openapi.OpenAPI)
	})
	r.Route("/api/v1", func(r chi.Router) {

		r.Group(func(r chi.Router) {
			r.Use(stack.Auth)
			r.Get("/me", func(w http.ResponseWriter, r *http.Request) {
				v, e := app.Profile.Execute(r.Context(), transport.Principal(r))
				shared.Reply(w, r, 200, v, e)
			})
			teamsHandler.CollectionRoutes(r)

			r.Route("/teams/{teamID}", func(r chi.Router) {
				teamsHandler.Routes(r)
				projectsHandler.Routes(r)
				ticketsHandler.Routes(r)
				filesHandler.Routes(r)
			})
		})
	})

	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		shared.Reply(w, r, 0, nil, domain.NotFound())
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		shared.Reply(w, r, 0, nil, domain.Fail("method_not_allowed", "Метод недоступен"))
	})

	return r
}
