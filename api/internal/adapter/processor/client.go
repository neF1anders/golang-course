package processor

import (
	"context"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"

	"repo-stat/api/internal/domain"
	"repo-stat/platform/grpcclient"
	"repo-stat/platform/grpcerr"
	processorpb "repo-stat/proto/processor"
)

var errorMapping = map[codes.Code]error{
	codes.Unavailable: domain.ErrServiceUnavailable,
}

type Client struct {
	conn    *grpc.ClientConn
	client  processorpb.ProcessorClient
	timeout time.Duration
}

func NewClient(address string, timeout time.Duration) (*Client, error) {
	conn, err := grpcclient.New(address)
	if err != nil {
		return nil, err
	}
	return &Client{conn: conn, client: processorpb.NewProcessorClient(conn), timeout: timeout}, nil
}

func (c *Client) Name() string {
	return "processor"
}

func (c *Client) CheckHealth(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	return grpcclient.CheckHealth(ctx, c.conn)
}

func (c *Client) GetSubInfo(ctx context.Context) ([]domain.Repo, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	reply, err := c.client.GetSubInfo(ctx, &processorpb.Empty{})
	if err != nil {
		return nil, grpcerr.FromStatus(err, errorMapping, domain.ErrUpstreamFailure)
	}
	repos := make([]domain.Repo, 0, len(reply.GetSubscriptions()))
	for _, repo := range reply.GetSubscriptions() {
		repos = append(repos, domain.Repo{
			Name:        repo.GetName(),
			Description: repo.GetDescription(),
			Stars:       int(repo.GetStars()),
			Forks:       int(repo.GetForks()),
			CreatedAt:   repo.GetDate().AsTime(),
		})
	}
	return repos, nil
}

func (c *Client) Close() error {
	return c.conn.Close()
}
