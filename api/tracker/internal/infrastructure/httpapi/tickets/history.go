package tickets

import (
	"net/http"

	"bugtracker/tracker/internal/infrastructure/httpapi/transport"
)

func (s *Handler) History(w http.ResponseWriter, r *http.Request) {
	limit, e := transport.PageLimit(r)
	if e != nil {
		s.Reply(w, r, 0, nil, e)
		return
	}

	cursor, e := transport.IntCursor(r, -1)
	if e != nil {
		s.Reply(w, r, 0, nil, e)
		return
	}

	v, e := s.App.History.Execute(r.Context(), transport.Principal(r), transport.Param(r, "teamID"), transport.Param(r, "ticketID"), cursor, limit)

	s.Reply(w, r, 200, v, e)
}
