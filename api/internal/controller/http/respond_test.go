package http

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"repo-stat/api/internal/domain"
	"repo-stat/api/internal/dto"
)

func TestWriteErrorMapsDomainErrors(t *testing.T) {
	tests := []struct {
		err    error
		status int
	}{
		{domain.ErrInvalidSlug, http.StatusBadRequest},
		{domain.ErrRepositoryNotFound, http.StatusNotFound},
		{domain.ErrSubscriptionNotFound, http.StatusNotFound},
		{domain.ErrSubscriptionExists, http.StatusConflict},
		{domain.ErrUpstreamRateLimited, http.StatusServiceUnavailable},
		{domain.ErrServiceUnavailable, http.StatusServiceUnavailable},
		{domain.ErrUpstreamFailure, http.StatusBadGateway},
		{context.DeadlineExceeded, http.StatusGatewayTimeout},
		{errors.New("boom"), http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.err.Error(), func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/", nil)

			writeError(rec, req, discardLogger(), fmt.Errorf("wrapped: %w", tt.err))

			if rec.Code != tt.status {
				t.Fatalf("got status %d, want %d", rec.Code, tt.status)
			}
			var body dto.ErrorResponse
			if err := json.NewDecoder(rec.Body).Decode(&body); err != nil || body.Error == "" {
				t.Fatalf("expected JSON error body, got %q (%v)", rec.Body.String(), err)
			}
		})
	}
}

func TestWriteErrorHidesInternalDetails(t *testing.T) {
	rec := httptest.NewRecorder()

	writeError(rec, httptest.NewRequest(http.MethodGet, "/", nil), discardLogger(), errors.New("password=secret"))

	var body dto.ErrorResponse
	_ = json.NewDecoder(rec.Body).Decode(&body)
	if body.Error != "internal server error" {
		t.Fatalf("internal error leaked: %q", body.Error)
	}
}
