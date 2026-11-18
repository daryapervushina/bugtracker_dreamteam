package tickets

import (
	"bytes"
	"context"
	"encoding/json"
	"sort"

	"bugtracker/tracker/internal/application"
	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/application/mapping"
	"bugtracker/tracker/internal/application/ports"
	"bugtracker/tracker/internal/domain"
)

func ticketAudit(t domain.Ticket) json.RawMessage {
	input := dto.TicketInput{
		Title:          t.Data.Title,
		Description:    t.Data.Description,
		Steps:          t.Data.Steps,
		ExpectedResult: t.Data.ExpectedResult,
		ActualResult:   t.Data.ActualResult,
		Priority:       t.Data.Priority,
		PlanningReason: t.Data.PlanningReason,
		Deadline:       t.Data.Deadline,
		AttachmentIDs:  t.Data.AttachmentIDs,
	}
	var a *dto.AttemptView

	if t.LatestAttempt != nil {
		v := mapping.ToAttemptView(*t.LatestAttempt)
		a = &v
	}

	b, _ := json.Marshal(map[string]any{
		"details":        input,
		"status":         t.Status,
		"assignee_id":    t.AssigneeID,
		"reviewer_id":    t.ReviewerID,
		"cycle":          mapping.ToCycleView(t.Cycle, true, t.Release),
		"latest_attempt": a,
	})

	return b
}

func record(s *application.Runtime, ctx context.Context, r ports.Repositories, p ports.Principal, t domain.Ticket, kind string, before, after json.RawMessage) error {
	changes := map[string]any{}
	var old, next map[string]json.RawMessage

	if before != nil {
		if err := json.Unmarshal(before, &old); err != nil {
			return err
		}
	}

	if err := json.Unmarshal(after, &next); err != nil {
		return err
	}

	for k, v := range next {
		if !bytes.Equal(old[k], v) {
			changes[k] = map[string]any{"old": old[k], "new": v}
		}
	}

	raw, err := json.Marshal(changes)
	if err != nil {
		return err
	}

	event := dto.HistoryView{
		ID:         application.NewID(),
		TeamID:     t.TeamID,
		TicketID:   t.ID,
		Revision:   t.Revision,
		ActorID:    p.UserID,
		Kind:       kind,
		Changes:    raw,
		RecordedAt: s.Now(),
	}
	if err = r.Events.AppendHistory(ctx, event); err != nil {
		return err
	}

	recipients := map[string]bool{}
	switch kind {
	case "ticket.created", "ticket.reopen":
		members, e := r.Teams.Members(ctx, t.TeamID)
		if e != nil {
			return e
		}

		for _, m := range members {
			if m.Membership.CanDevelop() {
				recipients[m.Membership.UserID] = true
			}
		}
	case "ticket.assign":
		if t.AssigneeID != nil {
			recipients[*t.AssigneeID] = true
		}
	case "ticket.start", "ticket.submit", "ticket.reviewer":
		recipients[t.ReviewerID] = true
	case "ticket.review":
		if t.LatestAttempt != nil && t.LatestAttempt.Review != nil && t.LatestAttempt.Review.Result == "RETURNED" {
			recipients[t.LatestAttempt.AuthorID] = true
		}
	}

	delete(recipients, p.UserID)
	ids := make([]string, 0, len(recipients))
	for id := range recipients {
		ids = append(ids, id)
	}

	sort.Strings(ids)

	for _, id := range ids {
		m, e := r.Teams.Membership(ctx, t.TeamID, id)
		if e != nil {
			if application.Missing(e) {
				continue
			}

			return e
		}

		if !m.Active {
			continue
		}

		if e = r.Events.Notify(ctx, dto.NotificationView{
			ID:        application.NewID(),
			TeamID:    t.TeamID,
			UserID:    id,
			TicketID:  t.ID,
			EventID:   event.ID,
			Kind:      kind,
			Message:   notificationMessage(kind, t.Data.Title),
			CreatedAt: event.RecordedAt,
		}); e != nil {
			return e
		}
	}

	return nil
}

func notificationMessage(kind, title string) string {
	prefix := map[string]string{
		"ticket.created":  "Создан тикет: ",
		"ticket.reopen":   "Тикет переоткрыт: ",
		"ticket.assign":   "Вам назначен тикет: ",
		"ticket.start":    "Начата работа: ",
		"ticket.submit":   "Исправление ожидает проверки: ",
		"ticket.reviewer": "Вы назначены проверяющим: ",
		"ticket.review":   "Исправление возвращено: ",
	}
	return prefix[kind] + title
}
