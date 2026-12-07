package usecase

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"golang.org/x/sync/errgroup"

	"repo-stat/collector/internal/domain"
)

const maxConcurrentFetches = 5

type Collect struct {
	subscriptions domain.SubscriptionSource
	fetcher       domain.RepositoryFetcher
	publisher     domain.ResultPublisher
}

func NewCollect(subscriptions domain.SubscriptionSource, fetcher domain.RepositoryFetcher, publisher domain.ResultPublisher) *Collect {
	return &Collect{subscriptions: subscriptions, fetcher: fetcher, publisher: publisher}
}

func (uc *Collect) Execute(ctx context.Context) error {
	slugs, err := uc.subscriptions.List(ctx)
	if err != nil {
		return fmt.Errorf("list subscriptions: %w", err)
	}

	var (
		mu    sync.Mutex
		repos = make([]domain.Repo, 0, len(slugs))
	)
	group, groupCtx := errgroup.WithContext(ctx)
	group.SetLimit(maxConcurrentFetches)
	for _, slug := range slugs {
		group.Go(func() error {
			repo, err := uc.fetcher.Fetch(groupCtx, slug)
			if errors.Is(err, domain.ErrRepositoryNotFound) {
				return nil
			}
			if err != nil {
				return fmt.Errorf("fetch %s/%s: %w", slug.Owner, slug.Repo, err)
			}
			mu.Lock()
			repos = append(repos, repo)
			mu.Unlock()
			return nil
		})
	}
	if err := group.Wait(); err != nil {
		return err
	}
	return uc.publisher.Publish(ctx, repos)
}
