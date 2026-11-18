package privatehttp

import (
	"crypto/subtle"
	"net/http"
)

func Authorize(keys []string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		supplied := r.Header.Get("X-Service-Key")
		valid := 0
		for _, key := range keys {
			if key != "" {
				valid |= subtle.ConstantTimeCompare([]byte(supplied), []byte(key))
			}
		}
		if valid != 1 {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}
