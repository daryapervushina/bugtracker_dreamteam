package postgres

import (
	"context"

	"bugtracker/auth/internal/application/ports"
	"bugtracker/auth/internal/infrastructure/postgres/db"
	"bugtracker/auth/internal/infrastructure/postgres/identity"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct {
	Pool *pgxpool.Pool
}

func repos(executor db.Executor) ports.Repositories {
	identityRepo := identity.New(executor)

	return ports.Repositories{
		Users:    identityRepo,
		Sessions: identityRepo,
	}
}

func (s *Store) Read() ports.Repositories {
	return repos(s.Pool)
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

	if err = fn(repos(tx)); err != nil {
		return err
	}

	return db.Translate(tx.Commit(ctx))
}
