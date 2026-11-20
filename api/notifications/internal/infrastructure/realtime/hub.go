package realtime

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"
	"time"

	"bugtracker/notifications/internal/application/ports"

	"github.com/jackc/pgx/v5/pgxpool"
)

type subscriber struct {
	team, user, session string
	ch                  chan struct{}
}

type Hub struct {
	mu      sync.Mutex
	next    int
	clients map[int]subscriber
}

func New() *Hub {
	return &Hub{clients: map[int]subscriber{}}
}

func (h *Hub) Subscribe(team string, p ports.Principal) (<-chan struct{}, func()) {
	h.mu.Lock()
	id := h.next
	h.next++
	c := subscriber{team: team, user: p.UserID, session: p.SessionID, ch: make(chan struct{}, 1)}
	h.clients[id] = c
	h.mu.Unlock()

	return c.ch, func() {
		h.mu.Lock()
		delete(h.clients, id)
		h.mu.Unlock()
	}
}

func (h *Hub) wake(s ports.Signal) {
	h.mu.Lock()
	defer h.mu.Unlock()

	for _, c := range h.clients {
		if s.TeamID != "" && s.TeamID != c.team {
			continue
		}

		if s.UserID != "" && s.UserID != c.user {
			continue
		}

		if s.SessionID != "" && s.SessionID != c.session {
			continue
		}

		select {
		case c.ch <- struct{}{}:
		default:
		}
	}
}

func (h *Hub) Run(ctx context.Context, pool *pgxpool.Pool, log *slog.Logger) {
	for ctx.Err() == nil {
		err := h.listen(ctx, pool)

		if ctx.Err() != nil {
			return
		}

		log.Warn("notification listener reconnecting", "error", err)
		timer := time.NewTimer(time.Second)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}

func (h *Hub) listen(ctx context.Context, pool *pgxpool.Pool) error {
	conn, e := pool.Acquire(ctx)
	if e != nil {
		return e
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()

		_, _ = conn.Exec(cleanup, "UNLISTEN *")
		conn.Release()
	}()

	if _, e = conn.Exec(ctx, "LISTEN bugtracker_events"); e != nil {
		return e
	}

	h.wake(ports.Signal{})

	for {
		n, e := conn.Conn().WaitForNotification(ctx)
		if e != nil {
			return e
		}

		var signal ports.Signal
		if json.Unmarshal([]byte(n.Payload), &signal) == nil {
			h.wake(signal)
		}
	}
}
