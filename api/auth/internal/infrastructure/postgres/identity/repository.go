package identity

import "bugtracker/auth/internal/infrastructure/postgres/db"

type Repository struct {
	*db.Repository
}

func New(executor db.Executor) *Repository {
	return &Repository{Repository: &db.Repository{DB: executor}}
}
