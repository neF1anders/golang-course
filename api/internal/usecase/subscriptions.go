package usecase

import (
	"context"

	"repo-stat/api/internal/domain"
)

type Subscriptions struct {
	service SubscriptionService
	cache   Cache
}

func NewSubscriptions(service SubscriptionService, cache Cache) *Subscriptions {
	return &Subscriptions{service: service, cache: cache}
}

func (uc *Subscriptions) Subscribe(ctx context.Context, slug domain.Slug) error {
	if !slug.Valid() {
		return domain.ErrInvalidSlug
	}
	if err := uc.service.Subscribe(ctx, slug); err != nil {
		return err
	}
	_ = uc.cache.Delete(ctx, subInfoCacheKey)
	return nil
}

func (uc *Subscriptions) Unsubscribe(ctx context.Context, slug domain.Slug) error {
	if !slug.Valid() {
		return domain.ErrInvalidSlug
	}
	if err := uc.service.Unsubscribe(ctx, slug); err != nil {
		return err
	}
	_ = uc.cache.Delete(ctx, subInfoCacheKey)
	return nil
}

func (uc *Subscriptions) List(ctx context.Context) ([]domain.Slug, error) {
	return uc.service.List(ctx)
}
