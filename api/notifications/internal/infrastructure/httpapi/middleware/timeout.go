package middleware

import (
	"context"
	"net/http"
	"strings"
	"time"
)

func (s *Stack) Deadline(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/notifications/stream") {
			next.ServeHTTP(w, r)
			return
		}

		timeout := 15 * time.Second

		if strings.HasSuffix(r.URL.Path, "/uploads") || strings.Contains(r.URL.Path, "/attachments/") {
			timeout = 60 * time.Second
		}

		ctx, cancel := context.WithTimeout(r.Context(), timeout)
		defer cancel()

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
