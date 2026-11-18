package teams

import (
	"net/http"

	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/infrastructure/httpapi/transport"
)

func (s *Handler) Edit(w http.ResponseWriter, r *http.Request) {
	var in struct {
		dto.TeamInput
		transport.RevisionInput
	}
	if e := transport.Decode(w, r, &in); e != nil {
		s.Reply(w, r, 0, nil, e)
		return
	}

	rev, e := transport.Revision(in.ExpectedRevision)
	if e != nil {
		s.Reply(w, r, 0, nil, e)
		return
	}

	v, e := s.App.EditTeam.Execute(r.Context(), transport.Principal(r), transport.Param(r, "teamID"), transport.Key(r), rev, in.TeamInput)

	s.Reply(w, r, 200, v, e)
}
