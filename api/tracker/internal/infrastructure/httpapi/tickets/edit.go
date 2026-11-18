package tickets

import (
	"net/http"

	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/infrastructure/httpapi/transport"
)

func (s *Handler) Edit(w http.ResponseWriter, r *http.Request) {
	var in struct {
		dto.TicketInput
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

	v, e := s.App.EditTicket.Execute(r.Context(), transport.Principal(r), transport.Param(r, "teamID"), transport.Param(r, "ticketID"), transport.Key(r), rev, in.TicketInput)

	s.Reply(w, r, 200, v, e)
}
