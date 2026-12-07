package usecase

import (
	"context"
	"errors"
	"testing"

	"repo-stat/api/internal/domain"
)

type fakeCache struct {
	values  map[string][]domain.Repo
	getErr  error
	setErr  error
	deleted []string
}

func newFakeCache() *fakeCache {
	return &fakeCache{values: make(map[string][]domain.Repo)}
}

func (c *fakeCache) Get(_ context.Context, key string) ([]domain.Repo, bool, error) {
	if c.getErr != nil {
		return nil, false, c.getErr
	}
	value, ok := c.values[key]
	return value, ok, nil
}

func (c *fakeCache) Set(_ context.Context, key string, value []domain.Repo) error {
	if c.setErr != nil {
		return c.setErr
	}
	c.values[key] = value
	return nil
}

func (c *fakeCache) Delete(_ context.Context, key string) error {
	c.deleted = append(c.deleted, key)
	delete(c.values, key)
	return nil
}

type fakeFetcher struct {
	repos []domain.Repo
	err   error
	calls int
}

func (f *fakeFetcher) GetSubInfo(context.Context) ([]domain.Repo, error) {
	f.calls++
	return f.repos, f.err
}

type fakeRetriever struct {
	err error
}

func (r fakeRetriever) Subscribe(context.Context, domain.Slug) error   { return r.err }
func (r fakeRetriever) Unsubscribe(context.Context, domain.Slug) error { return r.err }
func (r fakeRetriever) SubInfo(context.Context) ([]domain.Slug, error) { return nil, r.err }

var goRepo = domain.Repo{Name: "golang/go", Stars: 1}

func TestGetSubInfoCacheMissFetchesAndStores(t *testing.T) {
	cache := newFakeCache()
	fetcher := &fakeFetcher{repos: []domain.Repo{goRepo}}

	repos, err := NewFetch(fetcher, cache).GetSubInfo(context.Background())

	if err != nil || len(repos) != 1 {
		t.Fatalf("got repos=%v err=%v", repos, err)
	}
	if fetcher.calls != 1 {
		t.Fatalf("fetcher called %d times, want 1", fetcher.calls)
	}
	if _, ok := cache.values[subInfoCacheKey]; !ok {
		t.Fatal("result was not stored in cache")
	}
}

func TestGetSubInfoCacheHitSkipsDownstream(t *testing.T) {
	cache := newFakeCache()
	cache.values[subInfoCacheKey] = []domain.Repo{goRepo}
	fetcher := &fakeFetcher{}

	repos, err := NewFetch(fetcher, cache).GetSubInfo(context.Background())

	if err != nil || len(repos) != 1 {
		t.Fatalf("got repos=%v err=%v", repos, err)
	}
	if fetcher.calls != 0 {
		t.Fatalf("fetcher called %d times on cache hit", fetcher.calls)
	}
}

func TestGetSubInfoWorksWhenCacheIsDown(t *testing.T) {
	cache := newFakeCache()
	cache.getErr = errors.New("redis is down")
	cache.setErr = errors.New("redis is down")
	fetcher := &fakeFetcher{repos: []domain.Repo{goRepo}}

	repos, err := NewFetch(fetcher, cache).GetSubInfo(context.Background())

	if err != nil || len(repos) != 1 {
		t.Fatalf("got repos=%v err=%v, want data from downstream", repos, err)
	}
}

func TestGetSubInfoReturnsDownstreamError(t *testing.T) {
	cache := newFakeCache()
	fetcher := &fakeFetcher{err: errors.New("processor is down")}

	if _, err := NewFetch(fetcher, cache).GetSubInfo(context.Background()); err == nil {
		t.Fatal("expected downstream error")
	}
	if _, ok := cache.values[subInfoCacheKey]; ok {
		t.Fatal("failed response must not be cached")
	}
}

func TestSubscriptionChangesInvalidateCache(t *testing.T) {
	slug := domain.Slug{}
	for name, change := range map[string]func(*RetrieverUseCase) error{
		"subscribe":   func(u *RetrieverUseCase) error { return u.Subscribe(context.Background(), slug) },
		"unsubscribe": func(u *RetrieverUseCase) error { return u.Unsubscribe(context.Background(), slug) },
	} {
		t.Run(name, func(t *testing.T) {
			cache := newFakeCache()
			cache.values[subInfoCacheKey] = []domain.Repo{goRepo}

			if err := change(NewRetrieverUseCase(fakeRetriever{}, cache)); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if _, ok := cache.values[subInfoCacheKey]; ok {
				t.Fatal("cache entry was not invalidated")
			}
		})
	}
}

func TestFailedSubscriptionChangeKeepsCache(t *testing.T) {
	cache := newFakeCache()
	usecase := NewRetrieverUseCase(fakeRetriever{err: errors.New("db error")}, cache)

	if err := usecase.Subscribe(context.Background(), domain.Slug{}); err == nil {
		t.Fatal("expected error")
	}
	if len(cache.deleted) != 0 {
		t.Fatal("cache must not be invalidated when the change failed")
	}
}

func TestGetSubInfoDoesNotCacheEmptyResult(t *testing.T) {
	cache := newFakeCache()
	fetcher := &fakeFetcher{}

	if _, err := NewFetch(fetcher, cache).GetSubInfo(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, ok := cache.values[subInfoCacheKey]; ok {
		t.Fatal("empty result must not be cached")
	}
}
