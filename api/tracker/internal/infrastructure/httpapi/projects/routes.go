package projects

import "github.com/go-chi/chi/v5"

func (h *Handler) Routes(r chi.Router) {
	r.Get("/projects", h.List)
	r.Post("/projects", h.Create)
	r.Get("/projects/{projectID}", h.Get)
	r.Put("/projects/{projectID}", h.Edit)
}
