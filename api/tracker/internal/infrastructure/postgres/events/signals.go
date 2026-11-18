package events

import (
	"context"
	"encoding/json"

	"bugtracker/tracker/internal/application/ports"
	"bugtracker/tracker/internal/infrastructure/postgres/db"

	sq "github.com/Masterminds/squirrel"
)

func (r *Repository) Signal(ctx context.Context, v ports.Signal) error {
	b, e := json.Marshal(v)
	if e != nil {
		return e
	}

	return r.Exec(ctx, db.Builder.Select().Column(sq.Expr("pg_notify('bugtracker_events', ?)", string(b))))
}
