package teams

import (
	"net/http"

	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/infrastructure/httpapi/transport"
)

func (s *Handler) EditMember(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Roles   []string `json:"roles"`
		IsOwner bool     `json:"is_owner"`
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

	v, e := s.App.UpdateMember.Execute(r.Context(), transport.Principal(r), transport.Param(r, "teamID"), transport.Key(r), rev, transport.Param(r, "userID"), dto.MemberInput{Roles: in.Roles, IsOwner: in.IsOwner})

	s.Reply(w, r, 200, v, e)
}
