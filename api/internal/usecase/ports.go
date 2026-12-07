package usecase

import (
	"context"

	"repo-stat/api/internal/domain"
)

type HealthChecker interface {
	Name() string
	CheckHealth(ctx context.Context) error
}

type StatsSource interface {
	GetSubInfo(ctx context.Context) ([]domain.Repo, error)
}

type SubscriptionService interface {
	Subscribe(ctx context.Context, slug domain.Slug) error
	Unsubscribe(ctx context.Context, slug domain.Slug) error
	List(ctx context.Context) ([]domain.Slug, error)
}

type Cache interface {
	Get(ctx context.Context, key string) (value []domain.Repo, found bool, err error)
	Set(ctx context.Context, key string, value []domain.Repo) error
	Delete(ctx context.Context, key string) error
}
