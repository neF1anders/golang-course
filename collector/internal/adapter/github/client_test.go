package github

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"repo-stat/collector/internal/domain"
)

func newTestClient(handler http.HandlerFunc) (*Client, func()) {
	server := httptest.NewServer(handler)
	client := NewClient()
	client.baseURL = server.URL
	return client, server.Close
}

func TestFetchDecodesRepository(t *testing.T) {
	client, closeServer := newTestClient(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/golang/go" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"full_name":"golang/go","description":"Go","stargazers_count":10,"forks_count":2,"created_at":"2014-08-19T04:33:40Z"}`))
	})
	defer closeServer()

	repo, err := client.Fetch(context.Background(), domain.Slug{Owner: "golang", Repo: "go"})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.Name != "golang/go" || repo.Stars != 10 || repo.Forks != 2 || repo.CreatedAt.Year() != 2014 {
		t.Fatalf("unexpected repo: %+v", repo)
	}
}

func TestFetchMapsErrors(t *testing.T) {
	tests := []struct {
		status int
		want   error
	}{
		{http.StatusNotFound, domain.ErrRepositoryNotFound},
		{http.StatusForbidden, domain.ErrGitHubRateLimited},
		{http.StatusTooManyRequests, domain.ErrGitHubRateLimited},
		{http.StatusInternalServerError, domain.ErrGitHubUnavailable},
	}
	for _, tt := range tests {
		t.Run(http.StatusText(tt.status), func(t *testing.T) {
			client, closeServer := newTestClient(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
			})
			defer closeServer()

			_, err := client.Fetch(context.Background(), domain.Slug{Owner: "golang", Repo: "go"})

			if !errors.Is(err, tt.want) {
				t.Fatalf("got %v, want %v", err, tt.want)
			}
		})
	}
}
