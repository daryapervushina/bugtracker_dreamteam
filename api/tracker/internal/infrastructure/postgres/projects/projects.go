package projects

import (
	"context"

	"bugtracker/tracker/internal/domain"
	"bugtracker/tracker/internal/infrastructure/postgres/db"

	sq "github.com/Masterminds/squirrel"
)

func (r *Repository) InsertProject(ctx context.Context, p domain.Project) error {
	if e := r.Exec(ctx, db.Builder.Insert("projects").Columns("id", "team_id", "name", "description", "author_id", "created_at").Values(p.ID, p.TeamID, p.Name, p.Description, p.AuthorID, p.CreatedAt)); e != nil {
		return e
	}

	return r.saveRepositories(ctx, p)
}

func (r *Repository) Project(ctx context.Context, team, id string, lock bool) (domain.Project, error) {
	b := db.Builder.Select("id::text", "team_id::text", "name", "description", "author_id::text", "revision", "created_at").From("projects").Where(sq.Eq{"team_id": team, "id": id})

	if lock {
		b = b.Suffix("FOR UPDATE")
	}

	var p domain.Project

	e := r.Row(ctx, b).Scan(&p.ID, &p.TeamID, &p.Name, &p.Description, &p.AuthorID, &p.Revision, &p.CreatedAt)
	if e != nil {
		return p, db.Translate(e)
	}

	p.Repositories, e = r.repositories(ctx, p.ID)

	return p, e
}

func (r *Repository) SaveProject(ctx context.Context, p domain.Project, rev int64) error {
	if e := r.CAS(ctx, db.Builder.Update("projects").SetMap(map[string]any{"name": p.Name, "description": p.Description, "revision": p.Revision}).Where(sq.Eq{"team_id": p.TeamID, "id": p.ID, "revision": rev})); e != nil {
		return e
	}

	return r.saveRepositories(ctx, p)
}

func (r *Repository) Projects(ctx context.Context, team string, limit int, cursor string) ([]domain.Project, error) {
	b := db.Builder.Select("id::text", "team_id::text", "name", "description", "author_id::text", "revision", "created_at").From("projects").Where(sq.Eq{"team_id": team}).OrderBy("id").Limit(uint64(limit))

	if cursor != "" {
		b = b.Where(sq.Gt{"id": cursor})
	}

	rows, e := r.Query(ctx, b)
	if e != nil {
		return nil, e
	}

	out := []domain.Project{}
	for rows.Next() {
		var p domain.Project
		if e = rows.Scan(&p.ID, &p.TeamID, &p.Name, &p.Description, &p.AuthorID, &p.Revision, &p.CreatedAt); e != nil {
			rows.Close()
			return nil, e
		}

		out = append(out, p)
	}

	e = rows.Err()
	rows.Close()

	if e != nil {
		return nil, e
	}

	for i := range out {
		out[i].Repositories, e = r.repositories(ctx, out[i].ID)
		if e != nil {
			return nil, e
		}
	}

	return out, nil
}

func (r *Repository) NextTicketNumber(ctx context.Context, team, id string) (int, error) {
	var n int

	e := r.Row(ctx, db.Builder.Update("projects").Set("next_ticket_number", sq.Expr("next_ticket_number+1")).Where(sq.Eq{"team_id": team, "id": id}).Suffix("RETURNING next_ticket_number-1")).Scan(&n)

	return n, db.Translate(e)
}
