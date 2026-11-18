package tickets

import (
	"context"

	"bugtracker/tracker/internal/domain"
	"bugtracker/tracker/internal/infrastructure/postgres/db"
)

func (r *Repository) InsertReview(ctx context.Context, id string, v domain.Review) error {
	return r.Exec(ctx, db.Builder.Insert("reviews").Columns("attempt_id", "result", "reason", "author_id", "recorded_at").Values(id, v.Result, v.Reason, v.AuthorID, v.RecordedAt))
}
