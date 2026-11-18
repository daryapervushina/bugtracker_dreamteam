package teams

import "github.com/go-chi/chi/v5"

func (h *Handler) CollectionRoutes(r chi.Router) {
	r.Get("/teams", h.List)
	r.Post("/teams", h.Create)
}

func (h *Handler) Routes(r chi.Router) {
	r.Get("/", h.Get)
	r.Put("/", h.Edit)
	r.Post("/archive", h.Archive)
	r.Post("/restore", h.Restore)
	r.Post("/leave", h.Leave)
	r.Get("/members", h.Members)
	r.Post("/members", h.AddMember)
	r.Put("/members/{userID}", h.EditMember)
	r.Delete("/members/{userID}", h.RemoveMember)
}
