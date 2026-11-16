package identity

import (
	"context"

	"bugtracker/auth/internal/domain"
	"bugtracker/auth/internal/infrastructure/postgres/db"

	sq "github.com/Masterminds/squirrel"
)

func (r *Repository) InsertUser(ctx context.Context, u domain.User) error {
	return r.Exec(ctx, db.Builder.Insert("users").Columns("id", "name", "email", "password_hash", "created_at").Values(u.ID, u.Name, u.Email, u.PasswordHash, u.CreatedAt))
}

func (r *Repository) UserByEmail(ctx context.Context, email string, lock bool) (domain.User, error) {
	return r.user(ctx, sq.Eq{"email": email}, lock)
}

func (r *Repository) UserByID(ctx context.Context, id string, lock bool) (domain.User, error) {
	return r.user(ctx, sq.Eq{"id": id}, lock)
}

func (r *Repository) user(ctx context.Context, where sq.Eq, lock bool) (domain.User, error) {
	b := db.Builder.Select("id::text", "name", "email", "password_hash", "created_at").From("users").Where(where)

	if lock {
		b = b.Suffix("FOR UPDATE")
	}

	var u domain.User

	e := r.Row(ctx, b).Scan(&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.CreatedAt)

	return u, db.Translate(e)
}

func (r *Repository) UpdatePassword(ctx context.Context, id, hash string) error {
	return r.Exec(ctx, db.Builder.Update("users").Set("password_hash", hash).Where(sq.Eq{"id": id}))
}
