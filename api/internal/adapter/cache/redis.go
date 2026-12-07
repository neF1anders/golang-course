package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"repo-stat/api/config"
	"repo-stat/api/internal/domain"
	"time"

	redis "github.com/redis/go-redis/v9"
)

type Cache struct {
	log    *slog.Logger
	client *redis.Client
	ttl    time.Duration
}

func New(log *slog.Logger, client *redis.Client, cacheConfig config.CacheConfig) *Cache {
	return &Cache{
		log:    log,
		client: client,
		ttl:    time.Duration(cacheConfig.TTLSeconds) * time.Second,
	}
}

type cachedRepo struct {
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Stars       int       `json:"stars"`
	Forks       int       `json:"forks"`
	CreatedAt   time.Time `json:"created_at"`
}

func (c *Cache) Get(ctx context.Context, key string) ([]domain.Repo, bool, error) {
	value, err := c.client.Get(ctx, key).Bytes()
	if errors.Is(err, redis.Nil) {
		c.log.Debug("cache miss", "key", key)
		return nil, false, nil
	}
	if err != nil {
		c.log.Warn("cache read failed", "key", key, "error", err)
		return nil, false, err
	}
	var cached []cachedRepo
	if err := json.Unmarshal(value, &cached); err != nil {
		c.log.Warn("cached value is corrupted", "key", key, "error", err)
		return nil, false, nil
	}
	repos := make([]domain.Repo, 0, len(cached))
	for _, repo := range cached {
		repos = append(repos, domain.Repo(repo))
	}
	c.log.Debug("cache hit", "key", key)
	return repos, true, nil
}

func (c *Cache) Set(ctx context.Context, key string, repos []domain.Repo) error {
	cached := make([]cachedRepo, 0, len(repos))
	for _, repo := range repos {
		cached = append(cached, cachedRepo(repo))
	}
	value, err := json.Marshal(cached)
	if err != nil {
		return fmt.Errorf("encode cache value: %w", err)
	}
	if err := c.client.Set(ctx, key, value, c.ttl).Err(); err != nil {
		c.log.Warn("cache write failed", "key", key, "error", err)
		return err
	}
	return nil
}

func (c *Cache) Delete(ctx context.Context, key string) error {
	if err := c.client.Del(ctx, key).Err(); err != nil {
		c.log.Warn("cache invalidation failed", "key", key, "error", err)
		return err
	}
	return nil
}
