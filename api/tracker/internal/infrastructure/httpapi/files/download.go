package files

import (
	"io"
	"mime"
	"net/http"
	"strconv"

	"bugtracker/tracker/internal/infrastructure/httpapi/transport"
)

func (s *Handler) Download(w http.ResponseWriter, r *http.Request) {
	u, body, e := s.App.Download.Execute(r.Context(), transport.Principal(r), transport.Param(r, "teamID"), transport.Param(r, "ticketID"), transport.Param(r, "attachmentID"))
	if e != nil {
		s.Reply(w, r, 0, nil, e)
		return
	}
	defer body.Close()

	w.Header().Set("Content-Type", u.MediaType)
	w.Header().Set("Content-Length", strconv.FormatInt(u.Size, 10))
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": u.FileName}))
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")

	if _, e = io.Copy(w, body); e != nil {
		s.Log.Warn("attachment transfer interrupted", "error", e)
	}
}
