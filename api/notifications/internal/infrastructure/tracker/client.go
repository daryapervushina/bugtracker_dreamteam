package tracker

import (
	"context"
	"errors"

	"bugtracker/notifications/internal/application/ports"
	"bugtracker/notifications/internal/domain"
	"bugtracker/notifications/internal/infrastructure/httpclient"
)

type Client struct{ RPC *httpclient.Client }

func (c *Client) Authorize(ctx context.Context, p ports.Principal, team string) error {
	err := c.RPC.Call(ctx, "/internal/teams/access", p.AccessToken, map[string]string{"team_id": team}, nil)
	if err == nil {
		return nil
	}
	var e *httpclient.Error
	if errors.As(err, &e) && ((e.Status == 401 && e.Code == "unauthorized") || (e.Status == 404 && e.Code == "not_found") || (e.Status == 422 && e.Code == "validation_failed")) {
		return &domain.Error{Code: e.Code, Message: e.Message, Fields: e.Fields}
	}
	return &domain.Error{Code: "service_unavailable", Message: "Сервис команд недоступен", Cause: err}
}
