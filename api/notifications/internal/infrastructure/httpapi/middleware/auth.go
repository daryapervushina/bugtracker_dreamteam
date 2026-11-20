package middleware

import (
	"net/http"
	"strings"

	"bugtracker/notifications/internal/domain"
	"bugtracker/notifications/internal/infrastructure/httpapi/transport"
)

func (s *Stack) Auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Fields(r.Header.Get("Authorization"))
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			s.Reply(w, r, 0, nil, domain.Fail("unauthorized", "Требуется вход"))
			return
		}

		p, e := s.App.Authenticate.Execute(r.Context(), parts[1])
		if e != nil {
			s.Reply(w, r, 0, nil, e)
			return
		}

		next.ServeHTTP(w, r.WithContext(transport.WithPrincipal(r.Context(), p)))
	})
}
