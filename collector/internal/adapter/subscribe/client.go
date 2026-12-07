package subscribe

import (
	"context"
	"time"

	"google.golang.org/grpc"

	"repo-stat/collector/internal/domain"
	"repo-stat/platform/grpcclient"
	"repo-stat/platform/grpcerr"
	subscribepb "repo-stat/proto/subscribe"
)

type Client struct {
	conn    *grpc.ClientConn
	client  subscribepb.SubscribeClient
	timeout time.Duration
}

func NewClient(address string, timeout time.Duration) (*Client, error) {
	conn, err := grpcclient.New(address)
	if err != nil {
		return nil, err
	}
	return &Client{conn: conn, client: subscribepb.NewSubscribeClient(conn), timeout: timeout}, nil
}

func (c *Client) List(ctx context.Context) ([]domain.Slug, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	reply, err := c.client.Subinfo(ctx, &subscribepb.Empty{})
	if err != nil {
		return nil, grpcerr.FromStatus(err, nil, domain.ErrSubscribeUnavailable)
	}
	slugs := make([]domain.Slug, 0, len(reply.GetSubscriptions()))
	for _, s := range reply.GetSubscriptions() {
		slugs = append(slugs, domain.Slug{Owner: s.GetOwner(), Repo: s.GetRepo()})
	}
	return slugs, nil
}

func (c *Client) Close() error {
	return c.conn.Close()
}
