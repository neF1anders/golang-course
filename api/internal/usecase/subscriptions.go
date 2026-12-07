package usecase

import (
	"context"
	"repo-stat/api/internal/domain"
)

type RetrieverUseCase struct {
	cache Cache
	db    Retriever
}

func NewRetrieverUseCase(db Retriever, cache Cache) *RetrieverUseCase {
	return &RetrieverUseCase{
		cache: cache,
		db:    db,
	}
}

func (u *RetrieverUseCase) Subscribe(ctx context.Context, slug domain.Slug) error {
	if err := u.db.Subscribe(ctx, slug); err != nil {
		return err
	}
	_ = u.cache.Delete(ctx, subInfoCacheKey)
	return nil
}
func (u *RetrieverUseCase) Unsubscribe(ctx context.Context, slug domain.Slug) error {
	if err := u.db.Unsubscribe(ctx, slug); err != nil {
		return err
	}
	_ = u.cache.Delete(ctx, subInfoCacheKey)
	return nil
}
func (u *RetrieverUseCase) SubInfo(ctx context.Context) ([]domain.Slug, error) {
	slugs, err := u.db.SubInfo(ctx)
	if err != nil {
		return nil, err
	}
	return slugs, nil
}
