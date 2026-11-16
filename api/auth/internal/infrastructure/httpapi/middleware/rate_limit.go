package middleware

import (
	"net/http"
	"sync"
	"time"

	"bugtracker/auth/internal/domain"
)

type rateEntry struct {
	start time.Time
	count int
}

type rateLimits struct {
	mu      sync.Mutex
	entries map[string]rateEntry
}

func (s *Stack) LimitAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := s.ClientIP(r)

		now := time.Now()
		s.limits.mu.Lock()

		for k, v := range s.limits.entries {
			if now.Sub(v.start) > time.Minute {
				delete(s.limits.entries, k)
			}
		}

		entry := s.limits.entries[ip]
		if entry.start.IsZero() {
			entry.start = now
		}

		entry.count++
		s.limits.entries[ip] = entry
		limit := s.Config.AuthRequestsPerMinute
		if limit == 0 {
			limit = 30
		}
		allowed := entry.count <= limit
		s.limits.mu.Unlock()

		if !allowed {
			w.Header().Set("Retry-After", "60")

			s.Reply(w, r, 0, nil, domain.Fail("rate_limited", "Слишком много попыток. Повторите позже"))

			return
		}

		next.ServeHTTP(w, r)
	})
}
