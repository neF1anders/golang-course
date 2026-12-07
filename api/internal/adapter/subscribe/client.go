package subscribe

import (
	"context"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"

	"repo-stat/api/internal/domain"
	"repo-stat/platform/grpcclient"
	"repo-stat/platform/grpcerr"
	subscribepb "repo-stat/proto/subscribe"
)

var commonMapping = map[codes.Code]error{
	codes.InvalidArgument:   domain.ErrInvalidSlug,
	codes.AlreadyExists:     domain.ErrSubscriptionExists,
	codes.ResourceExhausted: domain.ErrUpstreamRateLimited,
	codes.Unavailable:       domain.ErrServiceUnavailable,
}

var (
	subscribeMapping   = withNotFound(domain.ErrRepositoryNotFound)
	unsubscribeMapping = withNotFound(domain.ErrSubscriptionNotFound)
)

func withNotFound(notFound error) map[codes.Code]error {
	mapping := map[codes.Code]error{codes.NotFound: notFound}
	for code, err := range commonMapping {
		mapping[code] = err
	}
	return mapping
}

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

func (c *Client) Name() string {
	return "subscribe"
}

func (c *Client) CheckHealth(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	return grpcclient.CheckHealth(ctx, c.conn)
}

func (c *Client) Subscribe(ctx context.Context, slug domain.Slug) error {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	_, err := c.client.Subscribe(ctx, toData(slug))
	return grpcerr.FromStatus(err, subscribeMapping, domain.ErrUpstreamFailure)
}

func (c *Client) Unsubscribe(ctx context.Context, slug domain.Slug) error {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	_, err := c.client.Unsubscribe(ctx, toData(slug))
	return grpcerr.FromStatus(err, unsubscribeMapping, domain.ErrUpstreamFailure)
}

func (c *Client) List(ctx context.Context) ([]domain.Slug, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	reply, err := c.client.Subinfo(ctx, &subscribepb.Empty{})
	if err != nil {
		return nil, grpcerr.FromStatus(err, commonMapping, domain.ErrUpstreamFailure)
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

func toData(slug domain.Slug) *subscribepb.Data {
	return &subscribepb.Data{Owner: slug.Owner, Repo: slug.Repo}
}
