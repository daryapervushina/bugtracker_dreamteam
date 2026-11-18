package teams

import (
	"context"
	"encoding/json"
	"time"

	"bugtracker/tracker/internal/infrastructure/postgres/db"
)

func (r *Repository) AppendTeamEvent(ctx context.Context, id, team, actor, kind string, data json.RawMessage, now time.Time) error {
	return r.Exec(ctx, db.Builder.Insert("team_events").Columns("id", "team_id", "actor_id", "kind", "data", "recorded_at").Values(id, team, actor, kind, data, now))
}
