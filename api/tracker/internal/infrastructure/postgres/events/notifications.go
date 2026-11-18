package events

import (
	"context"
	"encoding/json"

	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/infrastructure/postgres/db"
)

func (r *Repository) Notify(ctx context.Context, v dto.NotificationView) error {
	data, err := json.Marshal(dto.Delivery{UserID: v.UserID, Notification: v})
	if err != nil {
		return err
	}
	return r.Exec(ctx, db.Builder.Insert("outbox").Columns("id", "payload", "created_at").Values(v.ID, data, v.CreatedAt))
}
