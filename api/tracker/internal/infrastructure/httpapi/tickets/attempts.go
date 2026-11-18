package tickets

import (
	"net/http"

	"bugtracker/tracker/internal/infrastructure/httpapi/transport"
)

func (s *Handler) Attempts(w http.ResponseWriter, r *http.Request) {
	limit, e := transport.PageLimit(r)
	if e != nil {
		s.Reply(w, r, 0, nil, e)
		return
	}

	cursor, e := transport.IntCursor(r, 0)
	if e != nil {
		s.Reply(w, r, 0, nil, e)
		return
	}

	v, e := s.App.Attempts.Execute(r.Context(), transport.Principal(r), transport.Param(r, "teamID"), transport.Param(r, "ticketID"), int(cursor), limit)

	s.Reply(w, r, 200, v, e)
}
