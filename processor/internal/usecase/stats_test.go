package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"repo-stat/processor/internal/domain"
)

type fakeStore struct {
	lists    [][]domain.Repo
	calls    int
	replaced []domain.Repo
}

func (s *fakeStore) List(context.Context) ([]domain.Repo, error) {
	s.calls++
	if s.calls > len(s.lists) {
		return s.lists[len(s.lists)-1], nil
	}
	return s.lists[s.calls-1], nil
}

func (s *fakeStore) ReplaceAll(_ context.Context, repos []domain.Repo) error {
	s.replaced = repos
	return nil
}

type fakeRequester struct {
	err      error
	requests int
}

func (r *fakeRequester) RequestCollection(context.Context) error {
	r.requests++
	return r.err
}

var goRepo = domain.Repo{Name: "golang/go"}

func newTestStats(store *fakeStore, requester *fakeRequester) *Stats {
	stats := NewStats(store, requester)
	stats.pollInterval = time.Millisecond
	return stats
}

func TestListReturnsStoredData(t *testing.T) {
	store := &fakeStore{lists: [][]domain.Repo{{goRepo}}}
	requester := &fakeRequester{}

	repos, err := newTestStats(store, requester).List(context.Background())

	if err != nil || len(repos) != 1 {
		t.Fatalf("got repos=%v err=%v", repos, err)
	}
	if requester.requests != 0 {
		t.Fatal("collection must not be requested when data exists")
	}
}

func TestListRequestsCollectionAndWaitsForData(t *testing.T) {
	store := &fakeStore{lists: [][]domain.Repo{{}, {}, {goRepo}}}
	requester := &fakeRequester{}

	repos, err := newTestStats(store, requester).List(context.Background())

	if err != nil || len(repos) != 1 {
		t.Fatalf("got repos=%v err=%v", repos, err)
	}
	if requester.requests != 1 {
		t.Fatalf("collection requested %d times, want 1", requester.requests)
	}
}

func TestListReturnsEmptyWhenNothingArrives(t *testing.T) {
	store := &fakeStore{lists: [][]domain.Repo{{}}}

	repos, err := newTestStats(store, &fakeRequester{}).List(context.Background())

	if err != nil || len(repos) != 0 {
		t.Fatalf("got repos=%v err=%v, want empty list", repos, err)
	}
}

func TestListReportsUnavailableCollector(t *testing.T) {
	store := &fakeStore{lists: [][]domain.Repo{{}}}
	requester := &fakeRequester{err: errors.New("kafka is down")}

	_, err := newTestStats(store, requester).List(context.Background())

	if !errors.Is(err, domain.ErrCollectorUnavailable) {
		t.Fatalf("got %v, want ErrCollectorUnavailable", err)
	}
}

func TestListStopsOnCanceledContext(t *testing.T) {
	store := &fakeStore{lists: [][]domain.Repo{{}}}
	stats := NewStats(store, &fakeRequester{})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := stats.List(ctx)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want context.Canceled", err)
	}
}
