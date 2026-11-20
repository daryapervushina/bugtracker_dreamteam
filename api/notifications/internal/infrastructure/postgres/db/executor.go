package db

import (
	"context"

	"bugtracker/notifications/internal/domain"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

var Builder = sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

func (r *Repository) Exec(ctx context.Context, b sq.Sqlizer) error {
	sql, args, err := b.ToSql()
	if err != nil {
		return err
	}

	_, err = r.DB.Exec(ctx, sql, args...)

	return Translate(err)
}

type errorRow struct {
	err error
}

func (r errorRow) Scan(...any) error {
	return r.err
}

func (r *Repository) Row(ctx context.Context, b sq.Sqlizer) pgx.Row {
	sql, args, e := b.ToSql()
	if e != nil {
		return errorRow{e}
	}

	return r.DB.QueryRow(ctx, sql, args...)
}

func (r *Repository) Query(ctx context.Context, b sq.Sqlizer) (pgx.Rows, error) {
	sql, args, e := b.ToSql()
	if e != nil {
		return nil, e
	}

	rows, e := r.DB.Query(ctx, sql, args...)

	return rows, Translate(e)
}

func (r *Repository) CAS(ctx context.Context, b sq.Sqlizer) error {
	sql, args, e := b.ToSql()
	if e != nil {
		return e
	}

	tag, e := r.DB.Exec(ctx, sql, args...)
	if e != nil {
		return Translate(e)
	}

	if tag.RowsAffected() != 1 {
		return domain.Conflict()
	}

	return nil
}
