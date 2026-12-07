package consumer

import (
	"context"
	"testing"

	"repo-stat/processor/internal/domain"
	"repo-stat/processor/internal/usecase"
)

type recordingStore struct {
	replaced bool
	repos    []domain.Repo
}

func (s *recordingStore) List(context.Context) ([]domain.Repo, error) { return s.repos, nil }

func (s *recordingStore) ReplaceAll(_ context.Context, repos []domain.Repo) error {
	s.replaced = true
	s.repos = repos
	return nil
}

func newHandler(store *recordingStore) *Results {
	return NewResults(usecase.NewStats(store, nil))
}

func TestHandleReplacesStoredRepositories(t *testing.T) {
	store := &recordingStore{}
	value := []byte(`{"repositories":[{"name":"golang/go","stars":10,"forks":2,"created_at":"2014-08-19T04:33:40Z"}]}`)

	if err := newHandler(store).Handle(context.Background(), value); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(store.repos) != 1 || store.repos[0].Name != "golang/go" || store.repos[0].Stars != 10 {
		t.Fatalf("unexpected repositories: %+v", store.repos)
	}
}

func TestHandleKeepsDataOnMalformedMessage(t *testing.T) {
	store := &recordingStore{repos: []domain.Repo{{Name: "golang/go"}}}

	if err := newHandler(store).Handle(context.Background(), []byte("not json")); err == nil {
		t.Fatal("expected decode error")
	}
	if store.replaced {
		t.Fatal("malformed message must not wipe stored data")
	}
}
