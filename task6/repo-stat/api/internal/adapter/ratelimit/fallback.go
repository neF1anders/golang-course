package ratelimit

import (
	"context"
	"log/slog"
)

type Limiter interface {
	Allow(ctx context.Context, key string) (bool, error)
}

type FallbackLimiter struct {
	primary  Limiter
	fallback Limiter
	log      *slog.Logger
}

func NewFallbackLimiter(primary, fallback Limiter, log *slog.Logger) *FallbackLimiter {
	return &FallbackLimiter{primary: primary, fallback: fallback, log: log}
}

func (l *FallbackLimiter) Allow(ctx context.Context, key string) (bool, error) {
	allowed, err := l.primary.Allow(ctx, key)
	if err == nil {
		return allowed, nil
	}
	l.log.Warn("primary rate limiter failed, using in-memory fallback", "error", err)
	return l.fallback.Allow(ctx, key)
}
