package tickets

import (
	"net/http"

	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/infrastructure/httpapi/transport"
)

func (s *Handler) Reopen(w http.ResponseWriter, r *http.Request) {
	var in struct {
		transport.RevisionInput
		dto.ReopenInput
	}
	if err := transport.Decode(w, r, &in); err != nil {
		s.Reply(w, r, 0, nil, err)
		return
	}

	rev, err := transport.Revision(in.ExpectedRevision)
	if err != nil {
		s.Reply(w, r, 0, nil, err)
		return
	}

	result, err := s.App.ReopenTicket.Execute(r.Context(), transport.Principal(r), transport.Param(r, "teamID"), transport.Param(r, "ticketID"), transport.Key(r), rev, in.ReopenInput)

	s.Reply(w, r, 200, result, err)
}
