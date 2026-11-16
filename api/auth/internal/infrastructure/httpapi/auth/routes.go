package auth

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func (h *Handler) PublicRoutes(r chi.Router, limit func(http.Handler) http.Handler) {
	r.With(limit).Post("/auth/register", h.Register)
	r.With(limit).Post("/auth/login", h.Login)
	r.With(limit).Post("/auth/refresh", h.Refresh)
}
