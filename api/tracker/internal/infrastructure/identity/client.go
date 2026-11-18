package identity

import (
	"context"
	"errors"

	"bugtracker/tracker/internal/application/ports"
	"bugtracker/tracker/internal/domain"
	"bugtracker/tracker/internal/infrastructure/httpclient"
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

func (c *Client) lookup(ctx context.Context, input any) (domain.User, error) {
	var result struct {
		Items []domain.User `json:"items"`
	}
	if err := c.RPC.Call(ctx, "/internal/users/lookup", "", input, &result); err != nil {
		return domain.User{}, translate(err)
	}
	if len(result.Items) != 1 {
		return domain.User{}, domain.NotFound()
	}
	return result.Items[0], nil
}

func (c *Client) UserByID(ctx context.Context, id string, _ bool) (domain.User, error) {
	return c.lookup(ctx, map[string]any{"ids": []string{id}})
}

func (c *Client) UserByEmail(ctx context.Context, email string, _ bool) (domain.User, error) {
	return c.lookup(ctx, map[string]any{"email": email})
}

func (c *Client) UsersByID(ctx context.Context, ids []string) (map[string]domain.User, error) {
	result := map[string]domain.User{}
	for start := 0; start < len(ids); start += 100 {
		batch := ids[start:min(start+100, len(ids))]
		var page struct {
			Items []domain.User `json:"items"`
		}
		if err := c.RPC.Call(ctx, "/internal/users/lookup", "", map[string]any{"ids": batch}, &page); err != nil {
			return nil, translate(err)
		}
		for _, u := range page.Items {
			result[u.ID] = u
		}
	}
	for _, id := range ids {
		if _, ok := result[id]; !ok {
			return nil, domain.NotFound()
		}
	}
	return result, nil
}
