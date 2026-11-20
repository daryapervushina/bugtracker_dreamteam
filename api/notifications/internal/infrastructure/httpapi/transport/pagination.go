package transport

import (
	"net/http"
	"strconv"

	"bugtracker/notifications/internal/domain"
)

func PageLimit(r *http.Request) (int, error) {
	if r.URL.Query().Get("limit") == "" {
		return 20, nil
	}

	n, e := strconv.Atoi(r.URL.Query().Get("limit"))
	if e != nil || n < 1 || n > 100 {
		return 0, domain.Invalid("limit", "Допустимо от 1 до 100")
	}

	return n, nil
}

func IntCursor(r *http.Request, fallback int64) (int64, error) {
	v := r.URL.Query().Get("cursor")
	if v == "" {
		return fallback, nil
	}

	n, e := strconv.ParseInt(v, 10, 64)
	if e != nil || n < 0 {
		return 0, domain.Invalid("cursor", "Некорректный курсор")
	}

	return n, nil
}

func BoolQuery(r *http.Request, name string) (bool, error) {
	v := r.URL.Query().Get(name)
	if v == "" {
		return false, nil
	}

	b, e := strconv.ParseBool(v)
	if e != nil {
		return false, domain.Invalid(name, "Нужно true или false")
	}

	return b, nil
}
