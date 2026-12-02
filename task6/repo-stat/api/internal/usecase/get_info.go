package usecase

import (
	"context"
	"repo-stat/api/internal/domain"
)

type Fetch struct {
	fetcher Fetcher
	cache   Cache
}

func NewFetch(fetcher Fetcher, cache Cache) *Fetch {
	return &Fetch{
		fetcher: fetcher,
		cache:   cache,
	}
}

const subInfoCacheKey = "api:subscriptions:info"

func (f *Fetch) GetSubInfo(ctx context.Context) ([]domain.Repo, error) {
	cached, found, err := f.cache.Get(ctx, subInfoCacheKey)
	if err == nil && found {
		return cached, nil
	}
	info, err := f.fetcher.GetSubInfo(ctx)
	if err != nil {
		return nil, err
	}
	if len(info) > 0 {
		_ = f.cache.Set(ctx, subInfoCacheKey, info)
	}
	return info, nil
}
