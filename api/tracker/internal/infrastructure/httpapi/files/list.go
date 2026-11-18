package files

import (
	"net/http"

	"bugtracker/tracker/internal/infrastructure/httpapi/transport"
)

func (s *Handler) List(w http.ResponseWriter, r *http.Request) {
	all, e := transport.BoolQuery(r, "include_removed")
	if e != nil {
		s.Reply(w, r, 0, nil, e)
		return
	}

	v, e := s.App.Attachments.Execute(r.Context(), transport.Principal(r), transport.Param(r, "teamID"), transport.Param(r, "ticketID"), all)

	s.Reply(w, r, 200, map[string]any{"items": v}, e)
}
