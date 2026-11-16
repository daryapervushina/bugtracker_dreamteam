package identity

import (
	"context"

	"bugtracker/auth/internal/domain"
	"bugtracker/auth/internal/infrastructure/postgres/db"

	sq "github.com/Masterminds/squirrel"
)

func (r *Repository) UsersByID(ctx context.Context, ids []string) ([]domain.User, error) {
	rows, err := r.Query(ctx, db.Builder.Select("id::text", "name", "email").From("users").Where(sq.Eq{"id": ids}))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	users := []domain.User{}
	for rows.Next() {
		var user domain.User
		if err = rows.Scan(&user.ID, &user.Name, &user.Email); err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, rows.Err()
}
