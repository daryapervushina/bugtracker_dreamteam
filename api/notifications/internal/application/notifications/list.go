package notifications

import (
	"context"

	"bugtracker/notifications/internal/application/dto"
	"bugtracker/notifications/internal/application/ports"
	"bugtracker/notifications/internal/domain"
)

type List struct {
	Repository ports.Repository
	Access     ports.Access
}

func (s List) Execute(ctx context.Context, p ports.Principal, team string, cursor int64, forward, unreadOnly bool, limit int) (dto.NotificationPage, error) {
	out := dto.NotificationPage{Items: []dto.NotificationView{}}
	if err := s.Access.Authorize(ctx, p, team); err != nil {
		return out, err
	}
	head, err := s.Repository.SequenceHead(ctx, team, p.UserID)
	if err != nil {
		return out, err
	}
	out.StreamCursor = head
	if forward && cursor > head {
		return out, domain.Invalid("Last-Event-ID", "Курсор находится в будущем")
	}
	rows, err := s.Repository.Notifications(ctx, team, p.UserID, cursor, forward, unreadOnly, limit+1)
	if err != nil {
		return out, err
	}
	if len(rows) > limit {
		rows = rows[:limit]
		out.NextCursor = rows[len(rows)-1].Sequence
	}
	out.Items = rows
	out.UnreadCount, err = s.Repository.UnreadCount(ctx, team, p.UserID)
	return out, err
}
