package commands

import (
	"context"
	"encoding/json"
	"time"

	"bugtracker/tracker/internal/application/ports"
	"bugtracker/tracker/internal/infrastructure/postgres/db"

	sq "github.com/Masterminds/squirrel"
)

func (r *Repository) Claim(ctx context.Context, user, key, fingerprint string, now time.Time) (ports.CommandRecord, error) {
	var c ports.CommandRecord

	if e := r.Exec(ctx, db.Builder.Insert("command_results").Columns("user_id", "key", "fingerprint", "created_at").Values(user, key, fingerprint, now).Suffix("ON CONFLICT(user_id,key) DO NOTHING")); e != nil {
		return c, e
	}

	var team *string

	e := r.Row(ctx, db.Builder.Select("fingerprint", "team_id::text", "result").From("command_results").Where(sq.Eq{"user_id": user, "key": key}).Suffix("FOR UPDATE")).Scan(&c.Fingerprint, &team, &c.Result)

	if team != nil {
		c.TeamID = *team
	}

	return c, db.Translate(e)
}

func (r *Repository) Complete(ctx context.Context, user, key, team string, result json.RawMessage) error {
	var scope any

	if team != "" {
		scope = team
	}

	return r.Exec(ctx, db.Builder.Update("command_results").Set("team_id", scope).Set("result", result).Where(sq.Eq{"user_id": user, "key": key}))
}
