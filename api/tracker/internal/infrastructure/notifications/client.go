package notifications

import (
	"context"

	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/infrastructure/httpclient"
)

type Client struct{ RPC *httpclient.Client }

func (c *Client) Send(ctx context.Context, event dto.Delivery) error {
	return c.RPC.Call(ctx, "/internal/notifications", "", event, nil)
}
