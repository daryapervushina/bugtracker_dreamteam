package commands

import "bugtracker/tracker/internal/infrastructure/postgres/db"

type Repository struct {
	*db.Repository
}

func New(executor db.Executor) *Repository {
	return &Repository{Repository: &db.Repository{DB: executor}}
}
