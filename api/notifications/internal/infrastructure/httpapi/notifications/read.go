package notifications

import (
	"net/http"

	"bugtracker/notifications/internal/infrastructure/httpapi/transport"
)

func (s *Handler) Read(w http.ResponseWriter, r *http.Request) {
	e := s.App.ReadNotification.Execute(r.Context(), transport.Principal(r), transport.Param(r, "teamID"), transport.Param(r, "notificationID"))

	s.Reply(w, r, 204, nil, e)
}
