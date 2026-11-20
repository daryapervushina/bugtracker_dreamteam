package db

import (
	"errors"

	"bugtracker/notifications/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func Translate(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.NotFound()
	}

	var e *pgconn.PgError
	if errors.As(err, &e) {
		switch e.Code {
		case "23505":
			return domain.Fail("already_exists", "Запись уже существует")
		case "40001", "40P01":
			return domain.Fail("concurrent_conflict", "Конкурирующее изменение. Повторите запрос")
		}
	}

	return err
}

func IsMissing(err error) bool {
	return errors.Is(err, pgx.ErrNoRows)
}
