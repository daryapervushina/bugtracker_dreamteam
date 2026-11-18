package files

import (
	"context"
	"time"

	"bugtracker/tracker/internal/application/ports"
	"bugtracker/tracker/internal/infrastructure/postgres/db"

	sq "github.com/Masterminds/squirrel"
)

var uploadColumns = []string{
	"id::text",
	"team_id::text",
	"project_id::text",
	"uploader_id::text",
	"file_name",
	"media_type",
	"size",
	"storage_key",
	"status",
	"created_at",
	"expires_at",
}

func (r *Repository) InsertUpload(ctx context.Context, u ports.Upload) error {
	return r.Exec(ctx, db.Builder.Insert("uploads").Columns("id", "team_id", "project_id", "uploader_id", "file_name", "media_type", "size", "storage_key", "status", "created_at", "expires_at").Values(u.ID, u.TeamID, u.ProjectID, u.UploaderID, u.FileName, u.MediaType, u.Size, u.StorageKey, u.Status, u.CreatedAt, u.ExpiresAt))
}

func (r *Repository) Upload(ctx context.Context, team, id string, lock bool) (ports.Upload, error) {
	b := db.Builder.Select(uploadColumns...).From("uploads").Where(sq.Eq{"id": id, "team_id": team})

	if lock {
		b = b.Suffix("FOR UPDATE")
	}

	var u ports.Upload

	e := r.Row(ctx, b).Scan(&u.ID, &u.TeamID, &u.ProjectID, &u.UploaderID, &u.FileName, &u.MediaType, &u.Size, &u.StorageKey, &u.Status, &u.CreatedAt, &u.ExpiresAt)

	return u, db.Translate(e)
}

func (r *Repository) SetUploadStatus(ctx context.Context, id, status string) error {
	return r.Exec(ctx, db.Builder.Update("uploads").Set("status", status).Where(sq.Eq{"id": id}))
}

func (r *Repository) ClaimExpired(ctx context.Context, now time.Time, limit int) ([]ports.Upload, error) {
	b := db.Builder.Select(uploadColumns...).From("uploads").Where(sq.Lt{"expires_at": now}).Where(sq.Eq{"status": []string{"UPLOADING", "READY", "DELETING"}}).OrderBy("expires_at").Limit(uint64(limit)).Suffix("FOR UPDATE SKIP LOCKED")
	rows, e := r.Query(ctx, b)
	if e != nil {
		return nil, e
	}

	out := []ports.Upload{}
	for rows.Next() {
		var u ports.Upload
		if e = rows.Scan(&u.ID, &u.TeamID, &u.ProjectID, &u.UploaderID, &u.FileName, &u.MediaType, &u.Size, &u.StorageKey, &u.Status, &u.CreatedAt, &u.ExpiresAt); e != nil {
			rows.Close()
			return nil, e
		}

		out = append(out, u)
	}

	e = rows.Err()
	rows.Close()

	if e != nil {
		return nil, e
	}

	for _, u := range out {
		if e = r.SetUploadStatus(ctx, u.ID, "DELETING"); e != nil {
			return nil, e
		}
	}

	return out, nil
}
