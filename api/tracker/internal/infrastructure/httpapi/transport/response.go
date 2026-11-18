package transport

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/domain"

	"github.com/go-chi/chi/v5/middleware"
)

func (s *Context) Reply(w http.ResponseWriter, r *http.Request, status int, data any, err error) {
	if err != nil {
		var e *domain.Error

		code, message := "internal_error", "Внутренняя ошибка сервера"
		var fields map[string]string
		status = 500

		if errors.As(err, &e) {
			code, message, fields = e.Code, e.Message, e.Fields
			switch code {
			case "unauthorized":
				status = 401
			case "not_found":
				status = 404
			case "forbidden":
				status = 403
			case "invalid_json", "invalid_cursor":
				status = 400
			case "method_not_allowed":
				status = 405
			case "validation_failed":
				status = 422
			case "rate_limited":
				status = 429
			case "storage_unavailable", "not_ready", "service_unavailable":
				status = 503
			default:
				status = 409
			}
		}

		if errors.Is(err, context.DeadlineExceeded) {
			status = 504
			code = "request_timeout"
			message = "Превышено время ожидания"
		}

		if status >= 500 {
			s.Log.ErrorContext(r.Context(), "request failed", "request_id", middleware.GetReqID(r.Context()), "error", err)

			if e != nil && e.Cause != nil {
				s.Log.ErrorContext(r.Context(), "upstream failure", "request_id", middleware.GetReqID(r.Context()), "cause", e.Cause)
			}
		}

		data = struct {
			Code      string            `json:"code"`
			Message   string            `json:"message"`
			Fields    map[string]string `json:"fields,omitempty"`
			RequestID string            `json:"request_id"`
		}{code, message, fields, middleware.GetReqID(r.Context())}
	}

	w.Header().Set("X-Request-ID", middleware.GetReqID(r.Context()))
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")

	if status == http.StatusNoContent {
		w.WriteHeader(status)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	if v, ok := data.(dto.MutationResult); ok {
		if v.Replayed {
			w.Header().Set("Idempotency-Replayed", "true")
		}

		data = v.Data
	}

	w.WriteHeader(status)

	if e := json.NewEncoder(w).Encode(data); e != nil {
		s.Log.Debug("response write failed", "error", e)
	}
}
