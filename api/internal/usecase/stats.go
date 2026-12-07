package usecase

import (
	"context"

	"repo-stat/api/internal/domain"
)

const subInfoCacheKey = "api:subscriptions:info"

type Stats struct {
	source StatsSource
	cache  Cache
}

func NewStats(source StatsSource, cache Cache) *Stats {
	return &Stats{source: source, cache: cache}
}

func (uc *Stats) GetSubInfo(ctx context.Context) ([]domain.Repo, error) {
	cached, found, err := uc.cache.Get(ctx, subInfoCacheKey)
	if err == nil && found {
		return cached, nil
	}
	repos, err := uc.source.GetSubInfo(ctx)
	if err != nil {
		return nil, err
	}
	if len(repos) > 0 {
		_ = uc.cache.Set(ctx, subInfoCacheKey, repos)
	}
	return repos, nil
}
