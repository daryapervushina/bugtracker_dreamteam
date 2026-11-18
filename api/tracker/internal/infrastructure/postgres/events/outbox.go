package events

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"bugtracker/tracker/internal/application/dto"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Queue struct {
	Pool     *pgxpool.Pool
	RetryMax time.Duration
}

func (q *Queue) Dispatch(ctx context.Context, send func(context.Context, dto.Delivery) error) (bool, error) {
	tx, err := q.Pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer func() {
		c, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = tx.Rollback(c)
	}()
	var locked bool
	if err = tx.QueryRow(ctx, "SELECT pg_try_advisory_xact_lock(44211600)").Scan(&locked); err != nil || !locked {
		return false, err
	}
	var id string
	var data []byte
	var due time.Time
	var attempts int
	err = tx.QueryRow(ctx, "SELECT id::text,payload,next_attempt_at,attempts FROM outbox WHERE delivered_at IS NULL ORDER BY sequence LIMIT 1 FOR UPDATE").Scan(&id, &data, &due, &attempts)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if time.Now().Before(due) {
		return false, nil
	}
	var event dto.Delivery
	if err = json.Unmarshal(data, &event); err != nil {
		return false, err
	}
	deliveryErr := send(ctx, event)
	if deliveryErr == nil {
		_, err = tx.Exec(ctx, "UPDATE outbox SET delivered_at=now() WHERE id=$1", id)
	} else {
		delay := time.Second * time.Duration(1<<min(attempts, 20))
		if delay > q.RetryMax {
			delay = q.RetryMax
		}
		_, err = tx.Exec(ctx, "UPDATE outbox SET attempts=attempts+1,next_attempt_at=now()+$2::interval WHERE id=$1", id, delay.String())
	}
	if err != nil {
		return false, err
	}
	if err = tx.Commit(ctx); err != nil {
		return false, err
	}
	return deliveryErr == nil, deliveryErr
}
