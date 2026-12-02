package ratelimit

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"

	"repo-stat/api/config"
)

func TestInMemLimiterAllowsBurstThenRejects(t *testing.T) {
	limiter := NewInMemLimiter(config.RateLimitConfig{RequestsPerSecond: 1, Burst: 3})

	for i := range 3 {
		allowed, err := limiter.Allow(context.Background(), "10.0.0.1")
		if err != nil || !allowed {
			t.Fatalf("request %d within burst: allowed=%v err=%v", i, allowed, err)
		}
	}
	allowed, err := limiter.Allow(context.Background(), "10.0.0.1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if allowed {
		t.Fatal("request over burst must be rejected")
	}
}

func TestInMemLimiterKeepsSeparateBucketPerClient(t *testing.T) {
	limiter := NewInMemLimiter(config.RateLimitConfig{RequestsPerSecond: 1, Burst: 1})

	if allowed, _ := limiter.Allow(context.Background(), "10.0.0.1"); !allowed {
		t.Fatal("first client first request must be allowed")
	}
	if allowed, _ := limiter.Allow(context.Background(), "10.0.0.1"); allowed {
		t.Fatal("first client second request must be rejected")
	}
	if allowed, _ := limiter.Allow(context.Background(), "10.0.0.2"); !allowed {
		t.Fatal("second client must have its own bucket")
	}
}

func TestInMemLimiterConcurrentAccess(t *testing.T) {
	const burst = 10
	limiter := NewInMemLimiter(config.RateLimitConfig{RequestsPerSecond: 1, Burst: burst})

	var allowedCount atomic.Int64
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() {
			if allowed, _ := limiter.Allow(context.Background(), "10.0.0.1"); allowed {
				allowedCount.Add(1)
			}
		})
	}
	wg.Wait()

	if got := allowedCount.Load(); got < burst || got > burst+1 {
		t.Fatalf("allowed %d requests, want about %d", got, burst)
	}
}
