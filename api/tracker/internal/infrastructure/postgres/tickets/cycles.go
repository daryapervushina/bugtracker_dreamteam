package tickets

import (
	"context"

	"bugtracker/tracker/internal/application/ports"
	"bugtracker/tracker/internal/domain"
	"bugtracker/tracker/internal/infrastructure/postgres/db"

	sq "github.com/Masterminds/squirrel"
)

func (r *Repository) saveCycle(ctx context.Context, t domain.Ticket) error {
	if e := r.Exec(ctx, db.Builder.Update("work_cycles").Set("is_current", false).Where(sq.Eq{"ticket_id": t.ID, "is_current": true}).Where(sq.NotEq{"id": t.Cycle.ID})); e != nil {
		return e
	}

	c := t.Cycle

	return r.Exec(ctx, db.Builder.Insert("work_cycles").Columns("id", "team_id", "ticket_id", "number", "is_current", "opened_by", "opened_at", "reason", "planning_reason", "deadline", "first_submitted_at", "closed_at").Values(c.ID, t.TeamID, t.ID, c.Number, true, c.OpenedBy, c.OpenedAt, c.Reason, c.PlanningReason, c.Deadline, c.FirstSubmittedAt, c.ClosedAt).Suffix("ON CONFLICT(id) DO UPDATE SET is_current=true,planning_reason=excluded.planning_reason,deadline=excluded.deadline,first_submitted_at=excluded.first_submitted_at,closed_at=excluded.closed_at"))
}

var cycleColumns = []string{
	"id::text",
	"number",
	"is_current",
	"opened_by::text",
	"opened_at",
	"reason",
	"planning_reason",
	"deadline",
	"first_submitted_at",
	"closed_at",
}

func (r *Repository) cycle(ctx context.Context, b sq.SelectBuilder) (ports.CycleRecord, error) {
	var c ports.CycleRecord

	e := r.Row(ctx, b).Scan(&c.Cycle.ID, &c.Cycle.Number, &c.Current, &c.Cycle.OpenedBy, &c.Cycle.OpenedAt, &c.Cycle.Reason, &c.Cycle.PlanningReason, &c.Cycle.Deadline, &c.Cycle.FirstSubmittedAt, &c.Cycle.ClosedAt)
	if e != nil {
		return c, db.Translate(e)
	}

	c.Release, e = r.release(ctx, c.Cycle.ID)

	return c, e
}

func (r *Repository) Cycles(ctx context.Context, team, ticket string, cursor, limit int) ([]ports.CycleRecord, error) {
	b := db.Builder.Select(cycleColumns...).From("work_cycles").Where(sq.Eq{"team_id": team, "ticket_id": ticket}).OrderBy("number DESC").Limit(uint64(limit))

	if cursor > 0 {
		b = b.Where(sq.Lt{"number": cursor})
	}

	rows, e := r.Query(ctx, b)
	if e != nil {
		return nil, e
	}

	out := []ports.CycleRecord{}
	for rows.Next() {
		var c ports.CycleRecord
		if e = rows.Scan(&c.Cycle.ID, &c.Cycle.Number, &c.Current, &c.Cycle.OpenedBy, &c.Cycle.OpenedAt, &c.Cycle.Reason, &c.Cycle.PlanningReason, &c.Cycle.Deadline, &c.Cycle.FirstSubmittedAt, &c.Cycle.ClosedAt); e != nil {
			rows.Close()
			return nil, e
		}

		out = append(out, c)
	}

	e = rows.Err()
	rows.Close()

	if e != nil {
		return nil, e
	}

	for i := range out {
		out[i].Release, e = r.release(ctx, out[i].Cycle.ID)
		if e != nil {
			return nil, e
		}
	}

	return out, nil
}
