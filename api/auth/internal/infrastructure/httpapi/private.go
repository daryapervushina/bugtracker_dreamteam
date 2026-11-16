package httpapi

import (
	"log/slog"
	"net/http"
	"strings"

	"bugtracker/auth/internal/application/usecases"
	"bugtracker/auth/internal/domain"
	"bugtracker/auth/internal/infrastructure/httpapi/transport"
	"bugtracker/auth/internal/infrastructure/privatehttp"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func Private(app *usecases.Set, trackerKey, notificationsKey string, log *slog.Logger) http.Handler {
	shared := &transport.Context{App: app, Log: log}
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.With(func(next http.Handler) http.Handler {
		return privatehttp.Authorize([]string{trackerKey, notificationsKey}, next)
	}).Post("/internal/sessions/introspect", func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Fields(r.Header.Get("Authorization"))
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			shared.Reply(w, r, 0, nil, domain.Fail("unauthorized", "Требуется вход"))
			return
		}
		p, err := app.Authenticate.Execute(r.Context(), parts[1])
		shared.Reply(w, r, 200, p, err)
	})
	r.With(func(next http.Handler) http.Handler { return privatehttp.Authorize([]string{trackerKey}, next) }).Post("/internal/users/lookup", func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Email string   `json:"email"`
			IDs   []string `json:"ids"`
		}
		if err := transport.Decode(w, r, &input); err != nil {
			shared.Reply(w, r, 0, nil, err)
			return
		}
		if (input.Email == "") == (len(input.IDs) == 0) || len(input.IDs) > 100 {
			shared.Reply(w, r, 0, nil, domain.Invalid("users", "Укажите email или до 100 идентификаторов"))
			return
		}
		items, err := app.Lookup.Execute(r.Context(), input.Email, input.IDs)
		shared.Reply(w, r, 200, map[string]any{"items": items}, err)
	})
	return r
}
