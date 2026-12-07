package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	db "repo-stat/subscribe/db/sqlc"
	"repo-stat/subscribe/internal/domain"
)

type Repository struct {
	pool    *pgxpool.Pool
	queries *db.Queries
}

func New(ctx context.Context, dsn string) (*Repository, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("create connection pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	return &Repository{pool: pool, queries: db.New(pool)}, nil
}

func (r *Repository) Close() {
	r.pool.Close()
}

func (r *Repository) List(ctx context.Context) ([]domain.Slug, error) {
	rows, err := r.queries.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list subscriptions: %w", err)
	}
	slugs := make([]domain.Slug, 0, len(rows))
	for _, row := range rows {
		slugs = append(slugs, domain.Slug{Owner: row.Owner, Repo: row.Repo})
	}
	return slugs, nil
}

func (r *Repository) Add(ctx context.Context, slug domain.Slug) error {
	inserted, err := r.queries.Push(ctx, db.PushParams{Owner: slug.Owner, Repo: slug.Repo})
	if err != nil {
		return fmt.Errorf("add subscription: %w", err)
	}
	if inserted == 0 {
		return domain.ErrSubscriptionExists
	}
	return nil
}

func (r *Repository) Remove(ctx context.Context, slug domain.Slug) error {
	deleted, err := r.queries.Delete(ctx, db.DeleteParams{Owner: slug.Owner, Repo: slug.Repo})
	if err != nil {
		return fmt.Errorf("remove subscription: %w", err)
	}
	if deleted == 0 {
		return domain.ErrSubscriptionNotFound
	}
	return nil
}
