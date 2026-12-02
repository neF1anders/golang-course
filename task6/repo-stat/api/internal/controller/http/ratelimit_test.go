package http

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"repo-stat/api/config"
	"repo-stat/api/internal/adapter/ratelimit"
	"repo-stat/api/internal/dto"
)

type failingLimiter struct{}

func (failingLimiter) Allow(context.Context, string) (bool, error) {
	return false, errors.New("limiter is down")
}

func newCountingHandler(calls *int) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		*calls++
		w.WriteHeader(http.StatusOK)
	})
}

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func doRequest(handler http.Handler, remoteAddr string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/subscriptions/info", nil)
	req.RemoteAddr = remoteAddr
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestRateLimitReturns429AndSkipsDownstream(t *testing.T) {
	limiter := ratelimit.NewInMemLimiter(config.RateLimitConfig{RequestsPerSecond: 1, Burst: 2})
	downstreamCalls := 0
	handler := RateLimit(limiter, discardLogger())(newCountingHandler(&downstreamCalls))

	for i := range 2 {
		if rec := doRequest(handler, "192.0.2.1:1234"); rec.Code != http.StatusOK {
			t.Fatalf("request %d: got status %d, want 200", i, rec.Code)
		}
	}
	rec := doRequest(handler, "192.0.2.1:1234")

	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("got status %d, want 429", rec.Code)
	}
	var body dto.ErrorResponse
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Error != "rate limit exceeded" {
		t.Fatalf("got error %q", body.Error)
	}
	if downstreamCalls != 2 {
		t.Fatalf("downstream called %d times, want 2", downstreamCalls)
	}
}

func TestRateLimitIsPerClientIP(t *testing.T) {
	limiter := ratelimit.NewInMemLimiter(config.RateLimitConfig{RequestsPerSecond: 1, Burst: 1})
	downstreamCalls := 0
	handler := RateLimit(limiter, discardLogger())(newCountingHandler(&downstreamCalls))

	doRequest(handler, "192.0.2.1:1111")
	if rec := doRequest(handler, "192.0.2.1:2222"); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("same IP with another port must share the limit, got %d", rec.Code)
	}
	if rec := doRequest(handler, "192.0.2.2:1111"); rec.Code != http.StatusOK {
		t.Fatalf("another IP must not be limited, got %d", rec.Code)
	}
}

func TestRateLimitFailsOpenOnLimiterError(t *testing.T) {
	downstreamCalls := 0
	handler := RateLimit(failingLimiter{}, discardLogger())(newCountingHandler(&downstreamCalls))

	if rec := doRequest(handler, "192.0.2.1:1234"); rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want 200", rec.Code)
	}
	if downstreamCalls != 1 {
		t.Fatalf("downstream called %d times, want 1", downstreamCalls)
	}
}
