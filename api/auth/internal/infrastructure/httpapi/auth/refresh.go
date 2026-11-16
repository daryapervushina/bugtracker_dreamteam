package auth

import (
	"net/http"

	"bugtracker/auth/internal/domain"
)

func (s *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	cookie, e := r.Cookie("bugtracker_refresh")
	if e != nil {
		s.Reply(w, r, 0, nil, domain.Fail("unauthorized", "Требуется вход"))
		return
	}

	v, e := s.App.Refresh.Execute(r.Context(), cookie.Value)
	if e != nil {
		s.clearCookie(w)
	}

	s.authReply(w, r, 200, v, e)
}
