package teams

import (
	"net/http"

	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/infrastructure/httpapi/transport"
)

func (s *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var in dto.TeamInput
	if e := transport.Decode(w, r, &in); e != nil {
		s.Reply(w, r, 0, nil, e)
		return
	}

	v, e := s.App.CreateTeam.Execute(r.Context(), transport.Principal(r), transport.Key(r), in)

	s.Reply(w, r, 201, v, e)
}
