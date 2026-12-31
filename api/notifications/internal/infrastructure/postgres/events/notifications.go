package events

import (
	"context"
	"time"

	"bugtracker/notifications/internal/application/dto"
	"bugtracker/notifications/internal/application/ports"
	"bugtracker/notifications/internal/domain"
	"bugtracker/notifications/internal/infrastructure/postgres/db"

	sq "github.com/Masterminds/squirrel"
)

func (r *Repository) Notify(ctx context.Context, v dto.NotificationView) error {
	b := db.Builder.Insert("notification_sequences").Columns("team_id", "user_id", "value").Values(v.TeamID, v.UserID, 1).Suffix("ON CONFLICT(team_id,user_id) DO UPDATE SET value=notification_sequences.value+1 RETURNING value")
	if e := r.Row(ctx, b).Scan(&v.Sequence); e != nil {
		return db.Translate(e)
	}

	if e := r.Exec(ctx, db.Builder.Insert("notifications").Columns("id", "team_id", "user_id", "ticket_id", "event_id", "sequence", "kind", "message", "created_at").Values(v.ID, v.TeamID, v.UserID, v.TicketID, v.EventID, v.Sequence, v.Kind, v.Message, v.CreatedAt)); e != nil {
		return e
	}

	return r.Signal(ctx, ports.Signal{Kind: "notifications", TeamID: v.TeamID, UserID: v.UserID})
}

func (r *Repository) Notifications(ctx context.Context, team, user string, cursor int64, forward, unreadOnly bool, limit int) ([]dto.NotificationView, error) {
	b := db.Builder.Select("id::text", "team_id::text", "user_id::text", "ticket_id::text", "event_id::text", "sequence", "kind", "message", "created_at", "read_at").From("notifications").Where(sq.Eq{"team_id": team, "user_id": user}).Limit(uint64(limit))

	if unreadOnly {
		b = b.Where(sq.Eq{"read_at": nil})
	}

	if forward {
		b = b.Where(sq.Gt{"sequence": cursor}).OrderBy("sequence ASC")
	} else {
		b = b.OrderBy("sequence DESC")

		if cursor > 0 {
			b = b.Where(sq.Lt{"sequence": cursor})
		}
	}

	rows, e := r.Query(ctx, b)
	if e != nil {
		return nil, e
	}
	defer rows.Close()

	out := []dto.NotificationView{}
	for rows.Next() {
		var v dto.NotificationView
		if e = rows.Scan(&v.ID, &v.TeamID, &v.UserID, &v.TicketID, &v.EventID, &v.Sequence, &v.Kind, &v.Message, &v.CreatedAt, &v.ReadAt); e != nil {
			return nil, e
		}

		out = append(out, v)
	}

	return out, rows.Err()
}

func (r *Repository) UnreadCount(ctx context.Context, team, user string) (int, error) {
	var n int

	e := r.Row(ctx, db.Builder.Select("count(*)").From("notifications").Where(sq.Eq{"team_id": team, "user_id": user, "read_at": nil})).Scan(&n)

	return n, e
}

func (r *Repository) SequenceHead(ctx context.Context, team, user string) (int64, error) {
	var n int64

	e := r.Row(ctx, db.Builder.Select("value").From("notification_sequences").Where(sq.Eq{"team_id": team, "user_id": user})).Scan(&n)
	if db.IsMissing(e) {
		return 0, nil
	}

	return n, e
}

func (r *Repository) MarkRead(ctx context.Context, team, user, id string, now time.Time) error {
	sql, args, e := db.Builder.Update("notifications").Set("read_at", sq.Expr("COALESCE(read_at,?)", now)).Where(sq.Eq{"id": id, "team_id": team, "user_id": user}).ToSql()
	if e != nil {
		return e
	}

	tag, e := r.DB.Exec(ctx, sql, args...)
	if e != nil {
		return db.Translate(e)
	}

	if tag.RowsAffected() != 1 {
		return domain.NotFound()
	}

	return nil
}
