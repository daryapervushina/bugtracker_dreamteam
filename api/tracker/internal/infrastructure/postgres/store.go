package postgres

import (
	"context"

	"bugtracker/tracker/internal/application/ports"
	"bugtracker/tracker/internal/infrastructure/postgres/commands"
	"bugtracker/tracker/internal/infrastructure/postgres/db"
	"bugtracker/tracker/internal/infrastructure/postgres/events"
	"bugtracker/tracker/internal/infrastructure/postgres/files"
	"bugtracker/tracker/internal/infrastructure/postgres/projects"
	"bugtracker/tracker/internal/infrastructure/postgres/teams"
	"bugtracker/tracker/internal/infrastructure/postgres/tickets"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct {
	Pool     *pgxpool.Pool
	Identity ports.UserRepository
}

func (s *Store) repos(executor db.Executor) ports.Repositories {
	filesRepo := files.New(executor)

	return ports.Repositories{
		Users:    s.Identity,
		Teams:    teams.New(executor),
		Projects: projects.New(executor),
		Tickets:  tickets.New(executor, filesRepo),
		Events:   events.New(executor),
		Commands: commands.New(executor),
		Files:    filesRepo,
	}
}

func (s *Store) Read() ports.Repositories {
	return s.repos(s.Pool)
}

func (s *Store) Do(ctx context.Context, fn func(ports.Repositories) error) error {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 5e9)
		defer cancel()

		_ = tx.Rollback(cleanup)
	}()

	if err = fn(s.repos(tx)); err != nil {
		return err
	}

	return db.Translate(tx.Commit(ctx))
}
