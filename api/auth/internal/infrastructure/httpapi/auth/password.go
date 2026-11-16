package auth

import (
	"net/http"

	"bugtracker/auth/internal/infrastructure/httpapi/transport"
)

func (s *Handler) Password(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Current string `json:"current_password"`
		Next    string `json:"new_password"`
	}
	if e := transport.Decode(w, r, &in); e != nil {
		s.Reply(w, r, 0, nil, e)
		return
	}

	e := s.App.ChangePassword.Execute(r.Context(), transport.Principal(r), in.Current, in.Next)
	if e == nil {
		s.clearCookie(w)
	}

	s.Reply(w, r, 204, nil, e)
}
