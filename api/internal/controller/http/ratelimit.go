package http

import (
	"context"
	"encoding/json"
	"log/slog"
	"net"
	"net/http"

	"repo-stat/api/internal/dto"
)

type RateLimiter interface {
	Allow(ctx context.Context, key string) (bool, error)
}

func RateLimit(limiter RateLimiter, log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := clientIP(r)
			allowed, err := limiter.Allow(r.Context(), key)
			if err != nil {
				log.Error("rate limiter failed, request is let through", "client", key, "error", err)
				next.ServeHTTP(w, r)
				return
			}
			if !allowed {
				log.Debug("rate limit exceeded", "client", key, "path", r.URL.Path)
				writeRateLimitExceeded(w, log)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func writeRateLimitExceeded(w http.ResponseWriter, log *slog.Logger) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusTooManyRequests)
	if err := json.NewEncoder(w).Encode(dto.ErrorResponse{Error: "rate limit exceeded"}); err != nil {
		log.Error("failed to write rate limit response", "error", err)
	}
}
