package notifications

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"bugtracker/notifications/internal/application/dto"
	"bugtracker/notifications/internal/domain"
	"bugtracker/notifications/internal/infrastructure/httpapi/transport"
)

func (s *Handler) Stream(w http.ResponseWriter, r *http.Request) {
	p := transport.Principal(r)

	team := transport.Param(r, "teamID")

	var cursor int64

	if v := r.Header.Get("Last-Event-ID"); v != "" {
		n, e := strconv.ParseInt(v, 10, 64)
		if e != nil || n < 0 {
			s.Reply(w, r, 0, nil, domain.Invalid("Last-Event-ID", "Некорректный курсор"))
			return
		}

		cursor = n
	}

	wake, unsubscribe := s.Hub.Subscribe(team, p)
	defer unsubscribe()

	rawAccess := strings.Fields(r.Header.Get("Authorization"))[1]
	fetch := func() (dto.NotificationPage, error) {
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		if _, err := s.App.Authenticate.Execute(ctx, rawAccess); err != nil {
			return dto.NotificationPage{}, err
		}

		return s.App.Notifications.Execute(ctx, p, team, cursor, true, false, 100)
	}
	page, e := fetch()
	if e != nil {
		s.Reply(w, r, 0, nil, e)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache, no-transform")
	w.Header().Set("X-Accel-Buffering", "no")
	controller := http.NewResponseController(w)
	_ = controller.SetWriteDeadline(time.Time{})
	write := func(event string, id int64, value any) error {
		_ = controller.SetWriteDeadline(time.Now().Add(5 * time.Second))

		if id > 0 {
			if _, err := fmt.Fprintf(w, "id: %d\n", id); err != nil {
				return err
			}
		}

		raw, err := json.Marshal(value)
		if err != nil {
			return err
		}

		if _, err = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, raw); err != nil {
			return err
		}

		return controller.Flush()
	}
	if e = write("ready", 0, map[string]int64{"cursor": cursor}); e != nil {
		return
	}

	heartbeat := time.NewTicker(s.Config.Heartbeat)
	defer heartbeat.Stop()

	expires := time.NewTimer(time.Until(p.ExpiresAt))
	defer expires.Stop()

	for {
		for _, v := range page.Items {
			if r.Context().Err() != nil || s.Config.Context.Err() != nil {
				return
			}

			if !time.Now().Before(p.ExpiresAt) {
				_ = write("access_lost", 0, map[string]string{"code": "unauthorized"})
				return
			}

			if e = write("notification.created", v.Sequence, v); e != nil {
				return
			}

			cursor = v.Sequence
		}

		if page.NextCursor == 0 {
			select {
			case <-r.Context().Done():
				return
			case <-s.Config.Context.Done():
				return
			case <-expires.C:
				_ = write("access_lost", 0, map[string]string{"code": "unauthorized"})
				return
			case <-wake:
			case <-heartbeat.C:
				_ = controller.SetWriteDeadline(time.Now().Add(5 * time.Second))

				if _, e = fmt.Fprint(w, ": heartbeat\n\n"); e != nil {
					return
				}

				if e = controller.Flush(); e != nil {
					return
				}
			}
		}

		page, e = fetch()
		if e != nil {
			var appErr *domain.Error
			if errors.As(e, &appErr) && (appErr.Code == "unauthorized" || appErr.Code == "not_found") {
				_ = write("access_lost", 0, map[string]string{"code": appErr.Code})
			} else if r.Context().Err() == nil && s.Config.Context.Err() == nil {
				s.Log.Warn("notification stream interrupted", "error", e)
			}

			return
		}
	}
}
