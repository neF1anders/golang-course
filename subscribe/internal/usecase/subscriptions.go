package usecase

import (
	"context"
	"fmt"

	"repo-stat/subscribe/internal/domain"
)

type Subscriptions struct {
	repository domain.SubscriptionRepository
	checker    domain.RepositoryChecker
}

func NewSubscriptions(repository domain.SubscriptionRepository, checker domain.RepositoryChecker) *Subscriptions {
	return &Subscriptions{repository: repository, checker: checker}
}

func (uc *Subscriptions) List(ctx context.Context) ([]domain.Slug, error) {
	return uc.repository.List(ctx)
}

func (uc *Subscriptions) Subscribe(ctx context.Context, slug domain.Slug) error {
	if !slug.Valid() {
		return domain.ErrInvalidSlug
	}
	if err := uc.checker.Exists(ctx, slug); err != nil {
		return fmt.Errorf("check %s/%s: %w", slug.Owner, slug.Repo, err)
	}
	return uc.repository.Add(ctx, slug)
}

func (uc *Subscriptions) Unsubscribe(ctx context.Context, slug domain.Slug) error {
	if !slug.Valid() {
		return domain.ErrInvalidSlug
	}
	return uc.repository.Remove(ctx, slug)
}
