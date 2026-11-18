package tickets

import (
	"net/http"

	"bugtracker/tracker/internal/infrastructure/httpapi/transport"
)

func (s *Handler) ChangeReviewer(w http.ResponseWriter, r *http.Request) {
	var in struct {
		transport.RevisionInput
		ReviewerID *string `json:"reviewer_id"`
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

	result, err := s.App.ChangeReviewer.Execute(r.Context(), transport.Principal(r), transport.Param(r, "teamID"), transport.Param(r, "ticketID"), transport.Key(r), rev, in.ReviewerID)

	s.Reply(w, r, 200, result, err)
}
