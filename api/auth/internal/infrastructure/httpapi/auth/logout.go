package auth

import (
	"net/http"

	"bugtracker/auth/internal/infrastructure/httpapi/transport"
)

func (s *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	e := s.App.Logout.Execute(r.Context(), transport.Principal(r))
	if e == nil {
		s.clearCookie(w)
	}

	s.Reply(w, r, 204, nil, e)
}
