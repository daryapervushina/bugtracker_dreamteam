package transport

import (
	"context"
	"net/http"

	"bugtracker/notifications/internal/application/ports"

	"github.com/go-chi/chi/v5"
)

type principalKey struct{}

func Principal(r *http.Request) ports.Principal {
	p, _ := r.Context().Value(principalKey{}).(ports.Principal)
	return p
}

func Param(r *http.Request, key string) string {
	return chi.URLParam(r, key)
}

func Key(r *http.Request) string {
	return r.Header.Get("Idempotency-Key")
}

func WithPrincipal(ctx context.Context, p ports.Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, p)
}
