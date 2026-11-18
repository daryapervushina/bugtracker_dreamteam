package tickets

import (
	"net/http"

	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/infrastructure/httpapi/transport"
)

func (s *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var in struct {
		dto.TicketInput
		AssigneeID *string `json:"assignee_id"`
	}
	if e := transport.Decode(w, r, &in); e != nil {
		s.Reply(w, r, 0, nil, e)
		return
	}

	v, e := s.App.CreateTicket.Execute(r.Context(), transport.Principal(r), transport.Param(r, "teamID"), transport.Param(r, "projectID"), transport.Key(r), in.TicketInput, in.AssigneeID)

	s.Reply(w, r, 201, v, e)
}
