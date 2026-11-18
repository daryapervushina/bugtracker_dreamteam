package teams

import (
	"net/http"

	"bugtracker/tracker/internal/infrastructure/httpapi/transport"
)

func (s *Handler) Get(w http.ResponseWriter, r *http.Request) {
	v, e := s.App.GetTeam.Execute(r.Context(), transport.Principal(r), transport.Param(r, "teamID"))

	s.Reply(w, r, 200, v, e)
}
