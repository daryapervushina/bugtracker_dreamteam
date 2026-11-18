package projects

import (
	"net/http"

	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/infrastructure/httpapi/transport"
)

func (s *Handler) Edit(w http.ResponseWriter, r *http.Request) {
	var in struct {
		dto.ProjectInput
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

	v, e := s.App.UpdateProject.Execute(r.Context(), transport.Principal(r), transport.Param(r, "teamID"), transport.Param(r, "projectID"), transport.Key(r), rev, in.ProjectInput)

	s.Reply(w, r, 200, v, e)
}
