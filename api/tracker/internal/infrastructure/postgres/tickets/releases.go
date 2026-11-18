package tickets

import (
	"context"

	"bugtracker/tracker/internal/domain"
	"bugtracker/tracker/internal/infrastructure/postgres/db"

	sq "github.com/Masterminds/squirrel"
)

func (r *Repository) release(ctx context.Context, cycle string) (*domain.Release, error) {
	var v domain.Release

	e := r.Row(ctx, db.Builder.Select("version", "published_date::text", "url", "recorded_by::text", "recorded_at").From("release_records").Where(sq.Eq{"cycle_id": cycle})).Scan(&v.Version, &v.PublishedDate, &v.URL, &v.RecordedBy, &v.RecordedAt)
	if e != nil {
		if db.IsMissing(e) {
			return nil, nil
		}

		return nil, db.Translate(e)
	}

	return &v, nil
}

func (r *Repository) InsertRelease(ctx context.Context, id string, v domain.Release) error {
	return r.Exec(ctx, db.Builder.Insert("release_records").Columns("cycle_id", "version", "published_date", "url", "recorded_by", "recorded_at").Values(id, v.Version, v.PublishedDate, v.URL, v.RecordedBy, v.RecordedAt))
}
