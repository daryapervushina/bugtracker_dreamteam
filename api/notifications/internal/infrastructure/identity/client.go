package identity

import (
	"context"
	"errors"

	"bugtracker/notifications/internal/application/ports"
	"bugtracker/notifications/internal/domain"
	"bugtracker/notifications/internal/infrastructure/httpclient"
)

type Client struct{ RPC *httpclient.Client }

func translate(err error) error {
	if err == nil {
		return nil
	}
	var e *httpclient.Error
	if errors.As(err, &e) && ((e.Status == 401 && e.Code == "unauthorized") || (e.Status == 404 && e.Code == "not_found") || (e.Status == 422 && e.Code == "validation_failed")) {
		return &domain.Error{Code: e.Code, Message: e.Message, Fields: e.Fields}
	}
	return &domain.Error{
		Code:    "service_unavailable",
		Message: "Сервис авторизации недоступен",
		Cause:   err,
	}
}

func (c *Client) Authenticate(ctx context.Context, token string) (ports.Principal, error) {
	var p ports.Principal
	err := c.RPC.Call(ctx, "/internal/sessions/introspect", token, nil, &p)
	p.AccessToken = token
	return p, translate(err)
}
