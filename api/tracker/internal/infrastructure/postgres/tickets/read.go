package tickets

import (
	"context"

	"bugtracker/tracker/internal/domain"
	"bugtracker/tracker/internal/infrastructure/postgres/db"

	sq "github.com/Masterminds/squirrel"
)

func (r *Repository) Ticket(ctx context.Context, team, id string, lock bool) (domain.Ticket, error) {
	b := db.Builder.Select("id::text", "team_id::text", "project_id::text", "number", "title", "description", "expected_result", "actual_result", "priority", "status", "author_id::text", "reviewer_id::text", "assignee_id::text", "attempt_count", "revision", "created_at", "updated_at").From("tickets").Where(sq.Eq{"team_id": team, "id": id})

	if lock {
		b = b.Suffix("FOR UPDATE")
	}

	var t domain.Ticket

	e := r.Row(ctx, b).Scan(&t.ID, &t.TeamID, &t.ProjectID, &t.Number, &t.Data.Title, &t.Data.Description, &t.Data.ExpectedResult, &t.Data.ActualResult, &t.Data.Priority, &t.Status, &t.AuthorID, &t.ReviewerID, &t.AssigneeID, &t.AttemptCount, &t.Revision, &t.CreatedAt, &t.UpdatedAt)
	if e != nil {
		return t, db.Translate(e)
	}

	rows, e := r.Query(ctx, db.Builder.Select("text").From("reproduction_steps").Where(sq.Eq{"ticket_id": id}).OrderBy("position"))
	if e != nil {
		return t, e
	}

	t.Data.Steps = []string{}
	for rows.Next() {
		var v string
		if e = rows.Scan(&v); e != nil {
			rows.Close()
			return t, e
		}

		t.Data.Steps = append(t.Data.Steps, v)
	}

	e = rows.Err()
	rows.Close()

	if e != nil {
		return t, e
	}

	c, e := r.cycle(ctx, db.Builder.Select(cycleColumns...).From("work_cycles").Where(sq.Eq{"team_id": team, "ticket_id": id, "is_current": true}))
	if e != nil {
		return t, e
	}

	t.Cycle = c.Cycle
	t.Release = c.Release
	t.Data.PlanningReason = c.Cycle.PlanningReason
	t.Data.Deadline = c.Cycle.Deadline
	files, e := r.Files.Attachments(ctx, team, id, false)
	if e != nil {
		return t, e
	}

	t.Data.AttachmentIDs = []string{}
	for _, f := range files {
		t.Data.AttachmentIDs = append(t.Data.AttachmentIDs, f.ID)
	}

	attempts, e := r.attemptRows(ctx, db.Builder.Select(attemptColumns...).From("fix_attempts").Where(sq.Eq{"team_id": team, "ticket_id": id, "cycle_id": c.Cycle.ID}).OrderBy("number DESC").Limit(1))
	if e != nil {
		return t, e
	}

	if len(attempts) > 0 {
		t.LatestAttempt = &attempts[0]
	}

	return t, nil
}
