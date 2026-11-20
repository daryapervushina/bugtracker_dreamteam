package httpapi

import (
	"log/slog"
	"net/http"

	"bugtracker/notifications/internal/application/dto"
	"bugtracker/notifications/internal/application/usecases"
	"bugtracker/notifications/internal/infrastructure/httpapi/transport"
	"bugtracker/notifications/internal/infrastructure/privatehttp"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func Private(app *usecases.Set, key string, log *slog.Logger) http.Handler {
	shared := &transport.Context{App: app, Log: log}
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(func(next http.Handler) http.Handler { return privatehttp.Authorize([]string{key}, next) })
	r.Post("/internal/notifications", func(w http.ResponseWriter, r *http.Request) {
		var in dto.Delivery
		if err := transport.Decode(w, r, &in); err != nil {
			shared.Reply(w, r, 0, nil, err)
			return
		}
		err := app.Receive.Execute(r.Context(), in)
		shared.Reply(w, r, 204, nil, err)
	})
	return r
}
