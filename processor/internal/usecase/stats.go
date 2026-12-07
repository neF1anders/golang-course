package usecase

import (
	"context"
	"fmt"
	"time"

	"repo-stat/processor/internal/domain"
)

type Stats struct {
	store        domain.RepoStore
	requester    domain.CollectionRequester
	pollInterval time.Duration
	pollAttempts int
}

func NewStats(store domain.RepoStore, requester domain.CollectionRequester) *Stats {
	return &Stats{
		store:        store,
		requester:    requester,
		pollInterval: 500 * time.Millisecond,
		pollAttempts: 5,
	}
}

func (uc *Stats) List(ctx context.Context) ([]domain.Repo, error) {
	repos, err := uc.store.List(ctx)
	if err != nil || len(repos) > 0 {
		return repos, err
	}
	if err := uc.requester.RequestCollection(ctx); err != nil {
		return nil, fmt.Errorf("%w: %w", domain.ErrCollectorUnavailable, err)
	}
	return uc.waitForData(ctx)
}

func (uc *Stats) Replace(ctx context.Context, repos []domain.Repo) error {
	return uc.store.ReplaceAll(ctx, repos)
}

func (uc *Stats) waitForData(ctx context.Context) ([]domain.Repo, error) {
	ticker := time.NewTicker(uc.pollInterval)
	defer ticker.Stop()
	for range uc.pollAttempts {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-ticker.C:
			repos, err := uc.store.List(ctx)
			if err != nil || len(repos) > 0 {
				return repos, err
			}
		}
	}
	return []domain.Repo{}, nil
}
