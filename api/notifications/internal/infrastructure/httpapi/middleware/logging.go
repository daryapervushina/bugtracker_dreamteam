package middleware

import (
	"errors"
	"net/http"
	"time"

	chimiddleware "github.com/go-chi/chi/v5/middleware"
)

func (s *Stack) Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Request-ID", chimiddleware.GetReqID(r.Context()))
		start := time.Now()

		ww := chimiddleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r)
		s.Log.InfoContext(r.Context(), "http request", "method", r.Method, "path", r.URL.Path, "status", ww.Status(), "duration_ms", time.Since(start).Milliseconds(), "request_id", chimiddleware.GetReqID(r.Context()))
	})
}

func (s *Stack) Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				s.Log.Error("handler panic", "panic", v, "request_id", chimiddleware.GetReqID(r.Context()))

				s.Reply(w, r, 0, nil, errors.New("handler panic"))
			}
		}()

		next.ServeHTTP(w, r)
	})
}
