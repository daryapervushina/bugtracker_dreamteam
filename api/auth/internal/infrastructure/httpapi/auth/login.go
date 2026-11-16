package auth

import (
	"net/http"

	"bugtracker/auth/internal/infrastructure/httpapi/transport"
)

func (s *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if e := transport.Decode(w, r, &in); e != nil {
		s.Reply(w, r, 0, nil, e)
		return
	}

	v, e := s.App.Login.Execute(r.Context(), in.Email, in.Password)

	s.authReply(w, r, 200, v, e)
}
