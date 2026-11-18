package tickets

import (
	"context"
	"encoding/base64"
	"encoding/json"

	"bugtracker/tracker/internal/application"
	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/application/ports"
	"bugtracker/tracker/internal/domain"
)

type Find struct {
	*application.Runtime
}

func (s Find) Execute(ctx context.Context, p ports.Principal, f dto.TicketFilter) (dto.TicketPage, error) {
	out := dto.TicketPage{Items: []dto.TicketSummary{}}
	err := s.ReadTeam(ctx, p, f.TeamID, func(r ports.Repositories, _ domain.Team, m domain.Membership) error {
		for _, v := range []struct {
			value, field string
		}{{f.ProjectID, "project_id"}, {f.AssigneeID, "assignee_id"}} {
			if v.value != "" && !(v.field == "assignee_id" && v.value == "unassigned") {
				if e := application.ValidID(v.value, v.field); e != nil {
					return e
				}
			}
		}

		if f.Status != "" && f.Status != "QUEUED" && f.Status != "IN_PROGRESS" && f.Status != "IN_REVIEW" && f.Status != "RETURNED" && f.Status != "CLOSED" {
			return domain.Invalid("status", "Неизвестное состояние")
		}

		if f.Priority != "" && f.Priority != "CRITICAL" && f.Priority != "HIGH" && f.Priority != "MEDIUM" && f.Priority != "LOW" {
			return domain.Invalid("priority", "Неизвестный приоритет")
		}

		f.UserID = p.UserID
		f.Tester = m.Tester
		f.Developer = m.Developer
		f.Now = s.Now()
		hash := filterHash(f)

		if f.Cursor != "" {
			b, e := base64.RawURLEncoding.DecodeString(f.Cursor)
			if e != nil {
				return domain.Invalid("cursor", "Некорректный курсор")
			}

			var c dto.TicketCursor
			if json.Unmarshal(b, &c) != nil || c.Filter != hash || application.ValidID(c.ID, "cursor") != nil {
				return domain.Invalid("cursor", "Курсор не соответствует фильтрам")
			}

			f.After = &c
		}

		limit := f.Limit
		f.Limit++
		items, e := r.Tickets.FindTickets(ctx, f)
		if e != nil {
			return e
		}

		if len(items) > limit {
			items = items[:limit]
			last := items[len(items)-1]
			b, _ := json.Marshal(dto.TicketCursor{
				ID:        last.ID,
				Priority:  last.Priority,
				Deadline:  last.Deadline,
				CreatedAt: last.CreatedAt,
				Filter:    hash,
			})
			out.NextCursor = base64.RawURLEncoding.EncodeToString(b)
		}

		out.Items = items

		return nil
	})

	return out, err
}
