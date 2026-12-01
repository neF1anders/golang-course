package cache

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"repo-stat/api/config"
	"repo-stat/api/internal/domain"
	"repo-stat/api/internal/dto"
	"time"

	redis "github.com/redis/go-redis/v9"
)

type Cache struct {
	log    *slog.Logger
	client *redis.Client
	ttl    time.Duration
}

func NewClient(log *slog.Logger, clientConfig config.Redis, cacheConfig config.CacheConfig) *Cache {
	db := redis.NewClient(&redis.Options{
		Addr:         clientConfig.Addr,
		Password:     clientConfig.Password,
		DB:           clientConfig.DB,
		Username:     clientConfig.User,
		MaxRetries:   clientConfig.MaxRetries,
		DialTimeout:  clientConfig.DialTimeout,
		ReadTimeout:  clientConfig.Timeout,
		WriteTimeout: clientConfig.Timeout,
	})
	return &Cache{
		log:    log,
		client: db,
		ttl:    time.Duration(cacheConfig.TTLSeconds) * time.Second,
	}
}

func (c *Cache) Get(ctx context.Context, key string) ([]domain.Repo, bool, error) {
	val, err := c.client.Get(ctx, key).Bytes()
	if errors.Is(err, redis.Nil) {
		c.log.Debug("cache miss", "key", key)
		return nil, false, nil
	}
	if err != nil {
		c.log.Error("failed to get value from cache", "key", key, "error", err)
		return nil, false, err
	}
	var unmarshalledVal []dto.Repo
	if err := json.Unmarshal(val, &unmarshalledVal); err != nil {
		c.log.Error("failed to unmarshal cached value", "key", key, "error", err)
		return nil, false, nil
	}
	returnValue := make([]domain.Repo, 0, len(unmarshalledVal))
	for _, el := range unmarshalledVal {
		returnValue = append(returnValue, domain.Repo{
			Name:        el.Name,
			Description: el.Description,
			Stars:       el.Stars,
			Forks:       el.Forks,
			Date:        el.Date,
		})
	}
	c.log.Debug("cache hit", "key", key)
	return returnValue, true, nil
}

func (c *Cache) Set(ctx context.Context, key string, value []domain.Repo) error {
	var putValue []dto.Repo
	for _, el := range value {
		putValue = append(putValue, dto.Repo{
			Name:        el.Name,
			Description: el.Description,
			Stars:       el.Stars,
			Forks:       el.Forks,
			Date:        el.Date,
		})
	}
	bytes, err := json.Marshal(putValue)
	if err != nil {
		c.log.Error("failed to marshal value for cache", "key", key, "error", err)
		return err
	}
	if err := c.client.Set(ctx, key, bytes, c.ttl).Err(); err != nil {
		c.log.Error("failed to set data in cache", "error", err)
		return err
	}
	return nil
}

func (c *Cache) Delete(ctx context.Context, key string) error {
	_, err := c.client.Del(ctx, key).Result()
	if err != nil {
		c.log.Error("failed to delete unsubscribed value from cache", "error", err)
		return err
	}
	return nil
}

func (c *Cache) Close() error {
	return c.client.Close()
}
