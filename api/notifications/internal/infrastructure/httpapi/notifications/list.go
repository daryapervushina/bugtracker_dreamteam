package notifications

import (
	"net/http"

	"bugtracker/notifications/internal/domain"
	"bugtracker/notifications/internal/infrastructure/httpapi/transport"
)

func (s *Handler) List(w http.ResponseWriter, r *http.Request) {
	limit, e := transport.PageLimit(r)
	if e != nil {
		s.Reply(w, r, 0, nil, e)
		return
	}

	cursor, e := transport.IntCursor(r, 0)
	if e != nil {
		s.Reply(w, r, 0, nil, e)
		return
	}

	raw := r.URL.Query().Get("unread_only")
	if raw != "" && raw != "true" && raw != "false" {
		s.Reply(w, r, 0, nil, domain.Invalid("unread_only", "Expected true or false"))
		return
	}

	v, e := s.App.Notifications.Execute(r.Context(), transport.Principal(r), transport.Param(r, "teamID"), cursor, false, raw == "true", limit)

	s.Reply(w, r, 200, v, e)
}
