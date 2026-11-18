package tickets

import (
	"net/http"
	"time"

	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/domain"
	"bugtracker/tracker/internal/infrastructure/httpapi/transport"
)

func (s *Handler) Find(w http.ResponseWriter, r *http.Request) {
	limit, e := transport.PageLimit(r)
	if e != nil {
		s.Reply(w, r, 0, nil, e)
		return
	}

	mine, e := transport.BoolQuery(r, "mine")
	if e != nil {
		s.Reply(w, r, 0, nil, e)
		return
	}

	overdue, e := transport.BoolQuery(r, "overdue")
	if e != nil {
		s.Reply(w, r, 0, nil, e)
		return
	}

	q := r.URL.Query()
	f := dto.TicketFilter{
		TeamID:     transport.Param(r, "teamID"),
		ProjectID:  q.Get("project_id"),
		Text:       q.Get("text"),
		Status:     q.Get("status"),
		Priority:   q.Get("priority"),
		AssigneeID: q.Get("assignee_id"),
		Mine:       mine,
		Overdue:    overdue,
		Cursor:     q.Get("cursor"),
		Limit:      limit,
	}
	for _, v := range []struct {
		name   string
		target **time.Time
	}{{"deadline_from", &f.DeadlineFrom}, {"deadline_to", &f.DeadlineTo}} {
		if raw := q.Get(v.name); raw != "" {
			at, err := time.Parse(time.RFC3339, raw)
			if err != nil {
				s.Reply(w, r, 0, nil, domain.Invalid(v.name, "Нужно время RFC3339 с часовым поясом"))
				return
			}

			*v.target = &at
		}
	}

	if f.DeadlineFrom != nil && f.DeadlineTo != nil && f.DeadlineFrom.After(*f.DeadlineTo) {
		s.Reply(w, r, 0, nil, domain.Invalid("deadline_from", "Начало периода позже конца"))
		return
	}

	v, e := s.App.FindTickets.Execute(r.Context(), transport.Principal(r), f)

	s.Reply(w, r, 200, v, e)
}
