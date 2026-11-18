package tickets

import (
	"context"
	"sort"

	"bugtracker/tracker/internal/application"
	"bugtracker/tracker/internal/application/ports"
	"bugtracker/tracker/internal/domain"
)

func attach(s *application.Runtime, ctx context.Context, r ports.Repositories, p ports.Principal, t domain.Ticket, ids []string) error {
	if len(ids) > 10 {
		return domain.Invalid("attachment_ids", "Допускается не более 10 файлов")
	}

	ordered := append([]string{}, ids...)
	sort.Strings(ordered)

	for _, id := range ordered {
		if e := application.ValidID(id, "attachment_ids"); e != nil {
			return e
		}

		u, e := r.Files.Upload(ctx, t.TeamID, id, true)
		if e != nil {
			return e
		}

		linked, e := r.Files.LinkedTicket(ctx, id)
		if e != nil {
			return e
		}

		if u.ProjectID != t.ProjectID {
			return domain.NotFound()
		}

		if linked == t.ID && u.Status == "ATTACHED" {
			continue
		}

		if linked != "" || u.UploaderID != p.UserID || u.Status != "READY" || !s.Now().Before(u.ExpiresAt) {
			return domain.Invalid("attachment_ids", "Загрузка недоступна для прикрепления")
		}

		if e = r.Files.SetUploadStatus(ctx, id, "ATTACHED"); e != nil {
			return e
		}
	}

	return r.Files.ReplaceAttachments(ctx, t.TeamID, t.ID, ids)
}
