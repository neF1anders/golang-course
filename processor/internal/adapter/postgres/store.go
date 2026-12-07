package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	db "repo-stat/processor/db/sqlc"
	"repo-stat/processor/internal/domain"
)

type Store struct {
	pool    *pgxpool.Pool
	queries *db.Queries
}

func New(ctx context.Context, dsn string) (*Store, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("create connection pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	return &Store{pool: pool, queries: db.New(pool)}, nil
}

func (s *Store) Close() {
	s.pool.Close()
}

func (s *Store) List(ctx context.Context) ([]domain.Repo, error) {
	rows, err := s.queries.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list repositories: %w", err)
	}
	repos := make([]domain.Repo, 0, len(rows))
	for _, row := range rows {
		repos = append(repos, domain.Repo{
			Name:        row.Name,
			Description: row.Description.String,
			Stars:       int(row.Stars.Int32),
			Forks:       int(row.Forks.Int32),
			CreatedAt:   row.Date.Time,
		})
	}
	return repos, nil
}

func (s *Store) ReplaceAll(ctx context.Context, repos []domain.Repo) (err error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer func() {
		if rollbackErr := tx.Rollback(ctx); rollbackErr != nil && !errors.Is(rollbackErr, pgx.ErrTxClosed) {
			err = errors.Join(err, fmt.Errorf("rollback: %w", rollbackErr))
		}
	}()

	queries := s.queries.WithTx(tx)
	if err := queries.DeleteAll(ctx); err != nil {
		return fmt.Errorf("delete repositories: %w", err)
	}
	for _, repo := range repos {
		if err := queries.Push(ctx, toPushParams(repo)); err != nil {
			return fmt.Errorf("insert repository %s: %w", repo.Name, err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}
	return nil
}

func toPushParams(repo domain.Repo) db.PushParams {
	return db.PushParams{
		Name:        repo.Name,
		Description: pgtype.Text{String: repo.Description, Valid: true},
		Stars:       pgtype.Int4{Int32: int32(repo.Stars), Valid: true},
		Forks:       pgtype.Int4{Int32: int32(repo.Forks), Valid: true},
		Date:        pgtype.Timestamptz{Time: repo.CreatedAt, Valid: !repo.CreatedAt.IsZero()},
	}
}
