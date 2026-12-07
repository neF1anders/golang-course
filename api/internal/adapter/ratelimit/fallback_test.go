package ratelimit

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"

	"repo-stat/api/config"
)

type stubLimiter struct {
	allowed bool
	err     error
	calls   int
}

func (s *stubLimiter) Allow(context.Context, string) (bool, error) {
	s.calls++
	return s.allowed, s.err
}

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestFallbackLimiterUsesPrimaryWhenHealthy(t *testing.T) {
	primary := &stubLimiter{allowed: false}
	fallback := &stubLimiter{allowed: true}

	allowed, err := NewFallbackLimiter(primary, fallback, discardLogger()).Allow(context.Background(), "10.0.0.1")

	if err != nil || allowed {
		t.Fatalf("got allowed=%v err=%v, want primary decision", allowed, err)
	}
	if fallback.calls != 0 {
		t.Fatal("fallback must not be called when primary works")
	}
}

func TestFallbackLimiterSwitchesToInMemoryOnError(t *testing.T) {
	primary := &stubLimiter{err: errors.New("redis is down")}
	fallback := NewInMemLimiter(config.RateLimitConfig{RequestsPerSecond: 1, Burst: 1})
	limiter := NewFallbackLimiter(primary, fallback, discardLogger())

	if allowed, err := limiter.Allow(context.Background(), "10.0.0.1"); err != nil || !allowed {
		t.Fatalf("first request: allowed=%v err=%v", allowed, err)
	}
	if allowed, err := limiter.Allow(context.Background(), "10.0.0.1"); err != nil || allowed {
		t.Fatalf("second request must be limited by fallback: allowed=%v err=%v", allowed, err)
	}
}
