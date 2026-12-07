package usecase

import (
	"context"
	"errors"
	"testing"

	"repo-stat/collector/internal/domain"
)

type fakeSource struct {
	slugs []domain.Slug
	err   error
}

func (s fakeSource) List(context.Context) ([]domain.Slug, error) { return s.slugs, s.err }

type fakeFetcher struct {
	errs map[string]error
}

func (f fakeFetcher) Fetch(_ context.Context, slug domain.Slug) (domain.Repo, error) {
	name := slug.Owner + "/" + slug.Repo
	if err := f.errs[name]; err != nil {
		return domain.Repo{}, err
	}
	return domain.Repo{Name: name}, nil
}

type fakePublisher struct {
	published [][]domain.Repo
}

func (p *fakePublisher) Publish(_ context.Context, repos []domain.Repo) error {
	p.published = append(p.published, repos)
	return nil
}

var slugs = []domain.Slug{{Owner: "golang", Repo: "go"}, {Owner: "kubernetes", Repo: "kubernetes"}}

func TestCollectPublishesAllRepositories(t *testing.T) {
	publisher := &fakePublisher{}

	err := NewCollect(fakeSource{slugs: slugs}, fakeFetcher{}, publisher).Execute(context.Background())

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(publisher.published) != 1 || len(publisher.published[0]) != 2 {
		t.Fatalf("got %v, want one batch with two repositories", publisher.published)
	}
}

func TestCollectSkipsDeletedRepositories(t *testing.T) {
	publisher := &fakePublisher{}
	fetcher := fakeFetcher{errs: map[string]error{"golang/go": domain.ErrRepositoryNotFound}}

	err := NewCollect(fakeSource{slugs: slugs}, fetcher, publisher).Execute(context.Background())

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := publisher.published[0]; len(got) != 1 || got[0].Name != "kubernetes/kubernetes" {
		t.Fatalf("got %v, want only kubernetes/kubernetes", got)
	}
}

func TestCollectDoesNotPublishPartialResultOnFailure(t *testing.T) {
	publisher := &fakePublisher{}
	fetcher := fakeFetcher{errs: map[string]error{"golang/go": domain.ErrGitHubRateLimited}}

	err := NewCollect(fakeSource{slugs: slugs}, fetcher, publisher).Execute(context.Background())

	if !errors.Is(err, domain.ErrGitHubRateLimited) {
		t.Fatalf("got %v, want ErrGitHubRateLimited", err)
	}
	if len(publisher.published) != 0 {
		t.Fatal("partial result must not be published")
	}
}

func TestCollectFailsWhenSubscriptionsAreUnavailable(t *testing.T) {
	publisher := &fakePublisher{}
	source := fakeSource{err: domain.ErrSubscribeUnavailable}

	err := NewCollect(source, fakeFetcher{}, publisher).Execute(context.Background())

	if !errors.Is(err, domain.ErrSubscribeUnavailable) {
		t.Fatalf("got %v, want ErrSubscribeUnavailable", err)
	}
	if len(publisher.published) != 0 {
		t.Fatal("nothing must be published")
	}
}
