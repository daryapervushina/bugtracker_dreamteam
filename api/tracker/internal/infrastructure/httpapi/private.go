package httpapi

import (
	"log/slog"
	"net/http"

	"bugtracker/tracker/internal/application/usecases"
	stack "bugtracker/tracker/internal/infrastructure/httpapi/middleware"
	"bugtracker/tracker/internal/infrastructure/httpapi/transport"
	"bugtracker/tracker/internal/infrastructure/privatehttp"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func Private(app *usecases.Set, key string, log *slog.Logger) http.Handler {
	shared := &transport.Context{App: app, Log: log}
	s := stack.New(shared)
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(func(next http.Handler) http.Handler { return privatehttp.Authorize([]string{key}, next) })
	r.Use(s.Auth)
	r.Post("/internal/teams/access", func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			TeamID string `json:"team_id"`
		}
		if err := transport.Decode(w, r, &input); err != nil {
			shared.Reply(w, r, 0, nil, err)
			return
		}
		v, err := app.GetTeam.Execute(r.Context(), transport.Principal(r), input.TeamID)
		shared.Reply(w, r, 200, v, err)
	})
	return r
}
