package tickets

import (
	"context"
	"strings"

	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/infrastructure/postgres/db"

	sq "github.com/Masterminds/squirrel"
)

const priorityRank = "CASE t.priority WHEN 'CRITICAL' THEN 0 WHEN 'HIGH' THEN 1 WHEN 'MEDIUM' THEN 2 ELSE 3 END"

func rank(priority string) int {
	switch priority {
	case "CRITICAL":
		return 0
	case "HIGH":
		return 1
	case "MEDIUM":
		return 2
	default:
		return 3
	}
}

func (r *Repository) FindTickets(ctx context.Context, f dto.TicketFilter) ([]dto.TicketSummary, error) {
	b := db.Builder.Select("t.id::text", "t.project_id::text", "t.number", "t.title", "t.status", "t.priority", "t.assignee_id::text", "t.reviewer_id::text", "c.deadline", "c.first_submitted_at", "t.created_at", "t.revision").From("tickets t").Join("work_cycles c ON c.ticket_id=t.id AND c.is_current").Where(sq.Eq{"t.team_id": f.TeamID})

	if f.ProjectID != "" {
		b = b.Where(sq.Eq{"t.project_id": f.ProjectID})
	}

	if f.Status != "" {
		b = b.Where(sq.Eq{"t.status": f.Status})
	}

	if f.Priority != "" {
		b = b.Where(sq.Eq{"t.priority": f.Priority})
	}

	if f.AssigneeID == "unassigned" {
		b = b.Where(sq.Eq{"t.assignee_id": nil})
	} else if f.AssigneeID != "" {
		b = b.Where(sq.Eq{"t.assignee_id": f.AssigneeID})
	}

	if f.Text != "" {
		text := "%" + strings.NewReplacer("\\", "\\\\", "%", "\\%", "_", "\\_").Replace(f.Text) + "%"
		b = b.Where(sq.Or{sq.ILike{"t.title": text}, sq.ILike{"t.description": text}})
	}

	if f.Mine {
		conditions := sq.Or{}

		if f.Developer {
			conditions = append(conditions, sq.Eq{"t.assignee_id": f.UserID})
		}

		if f.Tester {
			conditions = append(conditions, sq.Eq{"t.reviewer_id": f.UserID})
		}

		b = b.Where(conditions)
	}

	if f.Overdue {
		b = b.Where(sq.Eq{"c.first_submitted_at": nil}).Where(sq.Lt{"c.deadline": f.Now})
	}

	if f.DeadlineFrom != nil {
		b = b.Where(sq.GtOrEq{"c.deadline": *f.DeadlineFrom})
	}

	if f.DeadlineTo != nil {
		b = b.Where(sq.LtOrEq{"c.deadline": *f.DeadlineTo})
	}

	if f.After != nil {
		var deadline any = "infinity"

		if f.After.Deadline != nil {
			deadline = *f.After.Deadline
		}

		b = b.Where(sq.Expr("ROW("+priorityRank+",COALESCE(c.deadline,'infinity'::timestamptz),t.created_at,t.id)>ROW(?,?::timestamptz,?::timestamptz,?::uuid)", rank(f.After.Priority), deadline, f.After.CreatedAt, f.After.ID))
	}

	b = b.OrderBy(priorityRank, "c.deadline ASC NULLS LAST", "t.created_at", "t.id").Limit(uint64(f.Limit))
	rows, e := r.Query(ctx, b)
	if e != nil {
		return nil, e
	}
	defer rows.Close()

	out := []dto.TicketSummary{}
	for rows.Next() {
		var v dto.TicketSummary
		if e = rows.Scan(&v.ID, &v.ProjectID, &v.Number, &v.Title, &v.Status, &v.Priority, &v.AssigneeID, &v.ReviewerID, &v.Deadline, &v.FirstSubmittedAt, &v.CreatedAt, &v.Revision); e != nil {
			return nil, e
		}

		v.Overdue = v.Deadline != nil && v.FirstSubmittedAt == nil && f.Now.After(*v.Deadline)
		out = append(out, v)
	}

	return out, rows.Err()
}
