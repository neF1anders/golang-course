package github

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"repo-stat/collector/internal/domain"
)

type Client struct {
	http    *http.Client
	baseURL string
}

func NewClient() *Client {
	return &Client{
		http:    &http.Client{Timeout: 10 * time.Second},
		baseURL: "https://api.github.com",
	}
}

type repositoryResponse struct {
	FullName    string    `json:"full_name"`
	Description string    `json:"description"`
	Stars       int       `json:"stargazers_count"`
	Forks       int       `json:"forks_count"`
	CreatedAt   time.Time `json:"created_at"`
}

func (c *Client) Fetch(ctx context.Context, slug domain.Slug) (domain.Repo, error) {
	url := fmt.Sprintf("%s/repos/%s/%s", c.baseURL, slug.Owner, slug.Repo)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return domain.Repo{}, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "repo-stat-collector")

	resp, err := c.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return domain.Repo{}, ctx.Err()
		}
		return domain.Repo{}, fmt.Errorf("%w: %w", domain.ErrGitHubUnavailable, err)
	}
	defer func() { _ = resp.Body.Close() }()

	if err := statusToError(resp.StatusCode); err != nil {
		return domain.Repo{}, err
	}
	var body repositoryResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return domain.Repo{}, fmt.Errorf("%w: decode response: %w", domain.ErrGitHubUnavailable, err)
	}
	return domain.Repo{
		Name:        body.FullName,
		Description: body.Description,
		Stars:       body.Stars,
		Forks:       body.Forks,
		CreatedAt:   body.CreatedAt,
	}, nil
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
