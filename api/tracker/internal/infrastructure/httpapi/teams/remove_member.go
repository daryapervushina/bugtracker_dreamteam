package teams

import (
	"net/http"

	"bugtracker/tracker/internal/infrastructure/httpapi/transport"
)

func (s *Handler) RemoveMember(w http.ResponseWriter, r *http.Request) {
	var in transport.RevisionInput
	if err := transport.Decode(w, r, &in); err != nil {
		s.Reply(w, r, 0, nil, err)
		return
	}

	rev, err := transport.Revision(in.ExpectedRevision)
	if err != nil {
		s.Reply(w, r, 0, nil, err)
		return
	}

	result, err := s.App.RemoveMember.Execute(r.Context(), transport.Principal(r), transport.Param(r, "teamID"), transport.Key(r), rev, transport.Param(r, "userID"))

	s.Reply(w, r, 200, result, err)
}
