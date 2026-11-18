package tickets

import (
	"context"

	"bugtracker/tracker/internal/domain"
	"bugtracker/tracker/internal/infrastructure/postgres/db"

	sq "github.com/Masterminds/squirrel"
)

func ticketValues(t domain.Ticket) map[string]any {
	return map[string]any{
		"title":           t.Data.Title,
		"description":     t.Data.Description,
		"expected_result": t.Data.ExpectedResult,
		"actual_result":   t.Data.ActualResult,
		"priority":        t.Data.Priority,
		"status":          t.Status,
		"reviewer_id":     t.ReviewerID,
		"assignee_id":     t.AssigneeID,
		"attempt_count":   t.AttemptCount,
		"revision":        t.Revision,
		"updated_at":      t.UpdatedAt,
	}
}

func (r *Repository) InsertTicket(ctx context.Context, t domain.Ticket) error {
	v := ticketValues(t)
	v["id"] = t.ID
	v["team_id"] = t.TeamID
	v["project_id"] = t.ProjectID
	v["number"] = t.Number
	v["author_id"] = t.AuthorID
	v["created_at"] = t.CreatedAt

	if e := r.Exec(ctx, db.Builder.Insert("tickets").SetMap(v)); e != nil {
		return e
	}

	if e := r.saveSteps(ctx, t); e != nil {
		return e
	}

	return r.saveCycle(ctx, t)
}

func (r *Repository) SaveTicket(ctx context.Context, t domain.Ticket, rev int64) error {
	if e := r.CAS(ctx, db.Builder.Update("tickets").SetMap(ticketValues(t)).Where(sq.Eq{"team_id": t.TeamID, "id": t.ID, "revision": rev})); e != nil {
		return e
	}

	if e := r.saveSteps(ctx, t); e != nil {
		return e
	}

	return r.saveCycle(ctx, t)
}

func (r *Repository) saveSteps(ctx context.Context, t domain.Ticket) error {
	if e := r.Exec(ctx, db.Builder.Delete("reproduction_steps").Where(sq.Eq{"ticket_id": t.ID})); e != nil {
		return e
	}

	for i, v := range t.Data.Steps {
		if e := r.Exec(ctx, db.Builder.Insert("reproduction_steps").Columns("ticket_id", "position", "text").Values(t.ID, i+1, v)); e != nil {
			return e
		}
	}

	return nil
}
