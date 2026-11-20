package notifications

import "github.com/go-chi/chi/v5"

func (h *Handler) Routes(r chi.Router) {
	r.Get("/notifications", h.List)
	r.Get("/notifications/stream", h.Stream)
	r.Put("/notifications/{notificationID}/read", h.Read)
}
