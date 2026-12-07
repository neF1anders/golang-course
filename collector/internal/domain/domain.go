package domain

import (
	"context"
	"errors"
	"time"
)

var (
	ErrRepositoryNotFound   = errors.New("repository not found on GitHub")
	ErrGitHubRateLimited    = errors.New("GitHub rate limit exceeded")
	ErrGitHubUnavailable    = errors.New("GitHub is unavailable")
	ErrSubscribeUnavailable = errors.New("subscribe service is unavailable")
)

type Slug struct {
	Owner string
	Repo  string
}

type Repo struct {
	Name        string
	Description string
	Stars       int
	Forks       int
	CreatedAt   time.Time
}

type RepositoryFetcher interface {
	Fetch(ctx context.Context, slug Slug) (Repo, error)
}

type SubscriptionSource interface {
	List(ctx context.Context) ([]Slug, error)
}

type ResultPublisher interface {
	Publish(ctx context.Context, repos []Repo) error
}
