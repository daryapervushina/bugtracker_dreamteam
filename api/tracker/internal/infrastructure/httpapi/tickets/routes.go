package tickets

import "github.com/go-chi/chi/v5"

func (h *Handler) Routes(r chi.Router) {
	r.Post("/projects/{projectID}/tickets", h.Create)
	r.Get("/tickets", h.Find)
	r.Get("/tickets/{ticketID}", h.Get)
	r.Put("/tickets/{ticketID}", h.Edit)
	r.Put("/tickets/{ticketID}/assignee", h.Assign)
	r.Put("/tickets/{ticketID}/reviewer", h.ChangeReviewer)
	r.Post("/tickets/{ticketID}/start", h.Start)
	r.Post("/tickets/{ticketID}/reopen", h.Reopen)
	r.Get("/tickets/{ticketID}/attempts", h.Attempts)
	r.Post("/tickets/{ticketID}/attempts", h.SubmitFix)
	r.Post("/tickets/{ticketID}/attempts/{attemptID}/review", h.ReviewFix)
	r.Get("/tickets/{ticketID}/cycles", h.Cycles)
	r.Post("/tickets/{ticketID}/cycles/{cycleID}/release", h.RecordRelease)
	r.Get("/tickets/{ticketID}/history", h.History)
}
