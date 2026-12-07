package github

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"repo-stat/subscribe/internal/domain"
)

type Client struct {
	http    *http.Client
	baseURL string
}

func NewClient() *Client {
	return &Client{
		http:    &http.Client{Timeout: 10 * time.Second},
		baseURL: "https://github.com",
	}
}

func (c *Client) Exists(ctx context.Context, slug domain.Slug) error {
	url := fmt.Sprintf("%s/%s/%s", c.baseURL, slug.Owner, slug.Repo)
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, url, nil)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("%w: %w", domain.ErrGitHubUnavailable, err)
	}
	_ = resp.Body.Close()
	return statusToError(resp.StatusCode)
}

func statusToError(code int) error {
	switch code {
	case http.StatusOK:
		return nil
	case http.StatusNotFound:
		return domain.ErrRepositoryNotFound
	case http.StatusTooManyRequests, http.StatusForbidden:
		return domain.ErrGitHubRateLimited
	default:
		return fmt.Errorf("%w: unexpected status %d", domain.ErrGitHubUnavailable, code)
	}
}
