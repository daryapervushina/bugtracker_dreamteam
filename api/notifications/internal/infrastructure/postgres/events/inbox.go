package events

import (
	"context"
	"time"

	"bugtracker/notifications/internal/application/dto"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Inbox struct {
	*Repository
	Pool *pgxpool.Pool
}

func (s *Inbox) Receive(ctx context.Context, in dto.Delivery) error {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		c, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = tx.Rollback(c)
	}()
	tag, err := tx.Exec(ctx, "INSERT INTO inbox(event_id,user_id) VALUES($1,$2) ON CONFLICT DO NOTHING", in.Notification.EventID, in.UserID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return tx.Commit(ctx)
	}
	in.Notification.UserID = in.UserID
	if err = New(tx).Notify(ctx, in.Notification); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
