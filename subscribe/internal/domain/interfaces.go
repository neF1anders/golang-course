package domain

import "context"

type RepositoryChecker interface {
	Exists(ctx context.Context, slug Slug) error
}

type SubscriptionRepository interface {
	List(ctx context.Context) ([]Slug, error)
	Add(ctx context.Context, slug Slug) error
	Remove(ctx context.Context, slug Slug) error
}
