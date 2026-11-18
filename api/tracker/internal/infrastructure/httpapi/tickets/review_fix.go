package tickets

import (
	"net/http"

	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/infrastructure/httpapi/transport"
)

func (s *Handler) ReviewFix(w http.ResponseWriter, r *http.Request) {
	var in struct {
		transport.RevisionInput
		dto.ReviewInput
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

	result, err := s.App.ReviewFix.Execute(r.Context(), transport.Principal(r), transport.Param(r, "teamID"), transport.Param(r, "ticketID"), transport.Key(r), rev, transport.Param(r, "attemptID"), in.ReviewInput)

	s.Reply(w, r, 201, result, err)
}
