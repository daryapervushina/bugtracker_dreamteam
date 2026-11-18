package teams

import (
	"net/http"

	"bugtracker/tracker/internal/infrastructure/httpapi/transport"
)

func (s *Handler) Members(w http.ResponseWriter, r *http.Request) {
	v, e := s.App.Members.Execute(r.Context(), transport.Principal(r), transport.Param(r, "teamID"))

	s.Reply(w, r, 200, v, e)
}
