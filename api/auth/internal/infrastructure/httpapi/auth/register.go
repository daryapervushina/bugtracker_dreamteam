package auth

import (
	"net/http"

	"bugtracker/auth/internal/infrastructure/httpapi/transport"
)

func (s *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if e := transport.Decode(w, r, &in); e != nil {
		s.Reply(w, r, 0, nil, e)
		return
	}

	v, e := s.App.Register.Execute(r.Context(), in.Name, in.Email, in.Password)

	s.authReply(w, r, 201, v, e)
}
