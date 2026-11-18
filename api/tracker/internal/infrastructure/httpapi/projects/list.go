package projects

import (
	"net/http"

	"bugtracker/tracker/internal/infrastructure/httpapi/transport"
)

func (s *Handler) List(w http.ResponseWriter, r *http.Request) {
	limit, e := transport.PageLimit(r)
	if e != nil {
		s.Reply(w, r, 0, nil, e)
		return
	}

	v, e := s.App.Projects.Execute(r.Context(), transport.Principal(r), transport.Param(r, "teamID"), r.URL.Query().Get("cursor"), limit)

	s.Reply(w, r, 200, v, e)
}
