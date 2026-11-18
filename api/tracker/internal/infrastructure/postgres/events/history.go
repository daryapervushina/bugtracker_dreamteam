package events

import (
	"context"

	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/infrastructure/postgres/db"

	sq "github.com/Masterminds/squirrel"
)

func (r *Repository) AppendHistory(ctx context.Context, v dto.HistoryView) error {
	return r.Exec(ctx, db.Builder.Insert("history_events").Columns("id", "team_id", "ticket_id", "revision", "actor_id", "kind", "changes", "recorded_at").Values(v.ID, v.TeamID, v.TicketID, v.Revision, v.ActorID, v.Kind, v.Changes, v.RecordedAt))
}

func (r *Repository) History(ctx context.Context, team, ticket string, before int64, limit int) ([]dto.HistoryView, error) {
	b := db.Builder.Select("id::text", "team_id::text", "ticket_id::text", "revision", "actor_id::text", "kind", "changes", "recorded_at").From("history_events").Where(sq.Eq{"team_id": team, "ticket_id": ticket}).OrderBy("revision DESC").Limit(uint64(limit))

	if before >= 0 {
		b = b.Where(sq.Lt{"revision": before})
	}

	rows, e := r.Query(ctx, b)
	if e != nil {
		return nil, e
	}
	defer rows.Close()

	out := []dto.HistoryView{}
	for rows.Next() {
		var v dto.HistoryView
		if e = rows.Scan(&v.ID, &v.TeamID, &v.TicketID, &v.Revision, &v.ActorID, &v.Kind, &v.Changes, &v.RecordedAt); e != nil {
			return nil, e
		}

		out = append(out, v)
	}

	return out, rows.Err()
}
