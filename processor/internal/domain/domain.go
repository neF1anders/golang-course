package domain

import (
	"context"
	"errors"
	"time"
)

var ErrCollectorUnavailable = errors.New("collector is unavailable")

type Repo struct {
	Name        string
	Description string
	Stars       int
	Forks       int
	CreatedAt   time.Time
}

type RepoStore interface {
	List(ctx context.Context) ([]Repo, error)
	ReplaceAll(ctx context.Context, repos []Repo) error
}

type CollectionRequester interface {
	RequestCollection(ctx context.Context) error
}
