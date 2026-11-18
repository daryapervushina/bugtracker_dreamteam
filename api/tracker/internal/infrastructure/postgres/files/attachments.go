package files

import (
	"context"

	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/infrastructure/postgres/db"

	sq "github.com/Masterminds/squirrel"
)

func (r *Repository) LinkedTicket(ctx context.Context, id string) (string, error) {
	var ticket string

	e := r.Row(ctx, db.Builder.Select("ticket_id::text").From("ticket_attachments").Where(sq.Eq{"upload_id": id})).Scan(&ticket)
	if db.IsMissing(e) {
		return "", nil
	}

	return ticket, db.Translate(e)
}

func (r *Repository) ReplaceAttachments(ctx context.Context, team, ticket string, ids []string) error {
	if e := r.Exec(ctx, db.Builder.Update("ticket_attachments").Set("active", false).Where(sq.Eq{"team_id": team, "ticket_id": ticket})); e != nil {
		return e
	}

	for _, id := range ids {
		if e := r.Exec(ctx, db.Builder.Insert("ticket_attachments").Columns("team_id", "ticket_id", "upload_id", "active").Values(team, ticket, id, true).Suffix("ON CONFLICT(ticket_id,upload_id) DO UPDATE SET active=true")); e != nil {
			return e
		}
	}

	return nil
}

func (r *Repository) Attachments(ctx context.Context, team, ticket string, all bool) ([]dto.AttachmentView, error) {
	b := db.Builder.Select("u.id::text", "u.file_name", "u.media_type", "u.size", "a.active").From("ticket_attachments a").Join("uploads u ON u.id=a.upload_id AND u.team_id=a.team_id").Where(sq.Eq{"a.team_id": team, "a.ticket_id": ticket}).OrderBy("u.id")

	if !all {
		b = b.Where(sq.Eq{"a.active": true})
	}

	rows, e := r.Query(ctx, b)
	if e != nil {
		return nil, e
	}
	defer rows.Close()

	out := []dto.AttachmentView{}
	for rows.Next() {
		var v dto.AttachmentView
		if e = rows.Scan(&v.ID, &v.FileName, &v.MediaType, &v.Size, &v.Active); e != nil {
			return nil, e
		}

		out = append(out, v)
	}

	return out, rows.Err()
}
