package teams

import (
	"net/http"

	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/infrastructure/httpapi/transport"
)

func (s *Handler) List(w http.ResponseWriter, r *http.Request) {
	include, e := transport.BoolQuery(r, "include_archived")
	if e != nil {
		s.Reply(w, r, 0, nil, e)
		return
	}

	p, e := s.App.Profile.Execute(r.Context(), transport.Principal(r))
	if e != nil {
		s.Reply(w, r, 0, nil, e)
		return
	}

	items := []dto.TeamView{}
	for _, v := range p.Teams {
		if include || !v.Archived {
			items = append(items, v)
		}
	}

	s.Reply(w, r, 200, map[string]any{"items": items}, nil)
}
