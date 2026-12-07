package ratelimit

import (
	"context"
	"fmt"
	"math"

	redis "github.com/redis/go-redis/v9"

	"repo-stat/api/config"
)

const keyPrefix = "ratelimit:"

var tokenBucketScript = redis.NewScript(`
local rate = tonumber(ARGV[1])
local burst = tonumber(ARGV[2])
local ttl = tonumber(ARGV[3])
local time = redis.call('TIME')
local now = tonumber(time[1]) + tonumber(time[2]) / 1000000

local state = redis.call('HMGET', KEYS[1], 'tokens', 'ts')
local tokens = tonumber(state[1])
local ts = tonumber(state[2])
if tokens == nil or ts == nil then
	tokens = burst
	ts = now
end

tokens = math.min(burst, tokens + math.max(0, now - ts) * rate)
local allowed = 0
if tokens >= 1 then
	tokens = tokens - 1
	allowed = 1
end

redis.call('HSET', KEYS[1], 'tokens', tostring(tokens), 'ts', tostring(now))
redis.call('EXPIRE', KEYS[1], ttl)
return allowed
`)

type RedisLimiter struct {
	client *redis.Client
	rps    int
	burst  int
	ttl    int
}

func NewRedisLimiter(client *redis.Client, cfg config.RateLimitConfig) *RedisLimiter {
	return &RedisLimiter{
		client: client,
		rps:    cfg.RequestsPerSecond,
		burst:  cfg.Burst,
		ttl:    bucketTTLSeconds(cfg),
	}
}

func (l *RedisLimiter) Allow(ctx context.Context, key string) (bool, error) {
	allowed, err := tokenBucketScript.Run(ctx, l.client, []string{keyPrefix + key}, l.rps, l.burst, l.ttl).Int()
	if err != nil {
		return false, fmt.Errorf("redis rate limiter: %w", err)
	}
	return allowed == 1, nil
}

func bucketTTLSeconds(cfg config.RateLimitConfig) int {
	if cfg.RequestsPerSecond <= 0 {
		return 1
	}
	return int(math.Ceil(float64(cfg.Burst)/float64(cfg.RequestsPerSecond))) + 1
}
