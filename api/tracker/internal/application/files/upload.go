package files

import (
	"context"
	"io"
	"path"
	"strings"
	"time"

	"bugtracker/tracker/internal/application"
	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/application/ports"
	"bugtracker/tracker/internal/domain"
)

type Upload struct {
	*application.Runtime
	Objects ports.ObjectStorage
}

func (s Upload) Execute(ctx context.Context, p ports.Principal, team, project, name, media string, size int64, body io.Reader) (dto.AttachmentView, error) {
	var out dto.AttachmentView
	name = path.Base(strings.ReplaceAll(name, "\\", "/"))
	if _, e := domain.Text(name, "file", 255, true); e != nil {
		return out, e
	}

	expected, ok := application.FileTypes[strings.ToLower(path.Ext(name))]
	if !ok || media != expected || size < 0 || size > application.MaxFileSize {
		return out, domain.Invalid("file", "Недопустимый тип файла или размер более 20 MiB")
	}

	u := ports.Upload{
		ID:         application.NewID(),
		TeamID:     team,
		ProjectID:  project,
		UploaderID: p.UserID,
		FileName:   name,
		MediaType:  media,
		Size:       size,
		Status:     "UPLOADING",
		CreatedAt:  s.Now(),
		ExpiresAt:  s.Now().Add(24 * time.Hour),
	}
	u.StorageKey = team + "/" + u.ID
	err := s.ReadTeam(ctx, p, team, func(r ports.Repositories, t domain.Team, _ domain.Membership) error {
		if e := t.Writable(); e != nil {
			return e
		}

		if e := application.ValidID(project, "project_id"); e != nil {
			return e
		}

		if _, e := r.Projects.Project(ctx, team, project, false); e != nil {
			return e
		}

		return r.Files.InsertUpload(ctx, u)
	})
	if err != nil {
		return out, err
	}

	if err = s.Objects.Put(ctx, u.StorageKey, u.MediaType, body, size); err != nil {
		return out, err
	}

	err = s.ReadTeam(ctx, p, team, func(r ports.Repositories, t domain.Team, _ domain.Membership) error {
		if e := t.Writable(); e != nil {
			return e
		}

		current, e := r.Files.Upload(ctx, team, u.ID, true)
		if e != nil {
			return e
		}

		if current.Status != "UPLOADING" || !s.Now().Before(current.ExpiresAt) {
			return domain.Fail("upload_expired", "Загрузка истекла")
		}

		return r.Files.SetUploadStatus(ctx, u.ID, "READY")
	})

	return dto.AttachmentView{ID: u.ID, FileName: name, MediaType: media, Size: size, Active: true}, err
}
