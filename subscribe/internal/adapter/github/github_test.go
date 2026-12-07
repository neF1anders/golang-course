package github

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"repo-stat/subscribe/internal/domain"
)

func newTestClient(handler http.HandlerFunc) (*Client, func()) {
	server := httptest.NewServer(handler)
	client := NewClient()
	client.baseURL = server.URL
	return client, server.Close
}

func TestExistsMapsStatusCodes(t *testing.T) {
	tests := []struct {
		status int
		want   error
	}{
		{http.StatusOK, nil},
		{http.StatusNotFound, domain.ErrRepositoryNotFound},
		{http.StatusTooManyRequests, domain.ErrGitHubRateLimited},
		{http.StatusForbidden, domain.ErrGitHubRateLimited},
		{http.StatusBadGateway, domain.ErrGitHubUnavailable},
	}
	for _, tt := range tests {
		t.Run(http.StatusText(tt.status), func(t *testing.T) {
			client, closeServer := newTestClient(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
			})
			defer closeServer()

			err := client.Exists(context.Background(), domain.Slug{Owner: "golang", Repo: "go"})

			if !errors.Is(err, tt.want) {
				t.Fatalf("got %v, want %v", err, tt.want)
			}
		})
	}
}

func TestExistsReturnsContextError(t *testing.T) {
	client, closeServer := newTestClient(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(200 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	})
	defer closeServer()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	err := client.Exists(ctx, domain.Slug{Owner: "golang", Repo: "go"})

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got %v, want context.DeadlineExceeded", err)
	}
}
