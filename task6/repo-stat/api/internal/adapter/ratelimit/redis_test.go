package ratelimit

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"repo-stat/api/config"
	"repo-stat/api/internal/adapter/redisclient"
)

func newTestRedisLimiter(t *testing.T, cfg config.RateLimitConfig) *RedisLimiter {
	t.Helper()
	addr := os.Getenv("REDIS_TEST_ADDR")
	if addr == "" {
		t.Skip("REDIS_TEST_ADDR is not set")
	}
	client := redisclient.New(config.Redis{Addr: addr, DialTimeout: time.Second, Timeout: time.Second})
	t.Cleanup(func() { _ = client.Close() })
	if err := client.Ping(context.Background()).Err(); err != nil {
		t.Skipf("redis is not reachable: %v", err)
	}
	return NewRedisLimiter(client, cfg)
}

func TestRedisLimiterAllowsBurstThenRejects(t *testing.T) {
	limiter := newTestRedisLimiter(t, config.RateLimitConfig{RequestsPerSecond: 1, Burst: 3})
	key := fmt.Sprintf("test-%d", time.Now().UnixNano())

	for i := range 3 {
		allowed, err := limiter.Allow(context.Background(), key)
		if err != nil || !allowed {
			t.Fatalf("request %d within burst: allowed=%v err=%v", i, allowed, err)
		}
	}
	allowed, err := limiter.Allow(context.Background(), key)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if allowed {
		t.Fatal("request over burst must be rejected")
	}
}

func TestRedisLimiterRefillsTokens(t *testing.T) {
	limiter := newTestRedisLimiter(t, config.RateLimitConfig{RequestsPerSecond: 10, Burst: 1})
	key := fmt.Sprintf("test-%d", time.Now().UnixNano())

	if allowed, _ := limiter.Allow(context.Background(), key); !allowed {
		t.Fatal("first request must be allowed")
	}
	if allowed, _ := limiter.Allow(context.Background(), key); allowed {
		t.Fatal("second immediate request must be rejected")
	}
	time.Sleep(150 * time.Millisecond)
	if allowed, _ := limiter.Allow(context.Background(), key); !allowed {
		t.Fatal("request after refill must be allowed")
	}
}

func TestRedisLimiterReturnsErrorWhenRedisIsDown(t *testing.T) {
	client := redisclient.New(config.Redis{Addr: "127.0.0.1:1", MaxRetries: -1, DialTimeout: 50 * time.Millisecond, Timeout: 50 * time.Millisecond})
	defer func() { _ = client.Close() }()
	limiter := NewRedisLimiter(client, config.RateLimitConfig{RequestsPerSecond: 1, Burst: 1})

	if _, err := limiter.Allow(context.Background(), "10.0.0.1"); err == nil {
		t.Fatal("expected error when redis is unreachable")
	}
}
