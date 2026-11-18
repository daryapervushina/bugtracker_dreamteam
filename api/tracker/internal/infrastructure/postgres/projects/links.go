package projects

import (
	"context"

	"bugtracker/tracker/internal/domain"
	"bugtracker/tracker/internal/infrastructure/postgres/db"

	sq "github.com/Masterminds/squirrel"
)

func (r *Repository) saveRepositories(ctx context.Context, p domain.Project) error {
	if e := r.Exec(ctx, db.Builder.Delete("project_repositories").Where(sq.Eq{"project_id": p.ID})); e != nil {
		return e
	}

	for i, v := range p.Repositories {
		if e := r.Exec(ctx, db.Builder.Insert("project_repositories").Columns("project_id", "position", "name", "url").Values(p.ID, i, v.Name, v.URL)); e != nil {
			return e
		}
	}

	return nil
}

func (r *Repository) repositories(ctx context.Context, id string) ([]domain.RepositoryLink, error) {
	rows, e := r.Query(ctx, db.Builder.Select("name", "url").From("project_repositories").Where(sq.Eq{"project_id": id}).OrderBy("position"))
	if e != nil {
		return nil, e
	}
	defer rows.Close()

	out := []domain.RepositoryLink{}
	for rows.Next() {
		var v domain.RepositoryLink
		if e = rows.Scan(&v.Name, &v.URL); e != nil {
			return nil, e
		}

		out = append(out, v)
	}

	return out, rows.Err()
}
