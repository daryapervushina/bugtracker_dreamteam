package tickets

import (
	"bugtracker/tracker/internal/application/ports"
	"bugtracker/tracker/internal/infrastructure/postgres/db"
)

type Repository struct {
	*db.Repository
	Files ports.FileRepository
}

func New(executor db.Executor, files ports.FileRepository) *Repository {
	return &Repository{Repository: &db.Repository{DB: executor}, Files: files}
}
