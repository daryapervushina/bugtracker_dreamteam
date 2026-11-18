package files

import "github.com/go-chi/chi/v5"

func (h *Handler) Routes(r chi.Router) {
	r.Post("/projects/{projectID}/uploads", h.Upload)
	r.Get("/tickets/{ticketID}/attachments", h.List)
	r.Get("/tickets/{ticketID}/attachments/{attachmentID}", h.Download)
}
