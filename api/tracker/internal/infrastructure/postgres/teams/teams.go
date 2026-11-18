package teams

import (
	"context"

	"bugtracker/tracker/internal/domain"
	"bugtracker/tracker/internal/infrastructure/postgres/db"

	sq "github.com/Masterminds/squirrel"
)

func (r *Repository) InsertTeam(ctx context.Context, t domain.Team) error {
	return r.Exec(ctx, db.Builder.Insert("teams").Columns("id", "name", "time_zone", "created_at").Values(t.ID, t.Name, t.TimeZone, t.CreatedAt))
}

func (r *Repository) Team(ctx context.Context, id, lock string) (domain.Team, error) {
	b := db.Builder.Select("id::text", "name", "time_zone", "archived", "revision", "created_at").From("teams").Where(sq.Eq{"id": id})

	if lock == "SHARE" {
		b = b.Suffix("FOR SHARE")
	}

	if lock == "UPDATE" {
		b = b.Suffix("FOR UPDATE")
	}

	var t domain.Team

	e := r.Row(ctx, b).Scan(&t.ID, &t.Name, &t.TimeZone, &t.Archived, &t.Revision, &t.CreatedAt)

	return t, db.Translate(e)
}

func (r *Repository) SaveTeam(ctx context.Context, t domain.Team, rev int64) error {
	return r.CAS(ctx, db.Builder.Update("teams").SetMap(map[string]any{"name": t.Name, "time_zone": t.TimeZone, "archived": t.Archived, "revision": t.Revision}).Where(sq.Eq{"id": t.ID, "revision": rev}))
}
