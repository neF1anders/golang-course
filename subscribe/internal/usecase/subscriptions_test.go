package usecase

import (
	"context"
	"errors"
	"testing"

	"repo-stat/subscribe/internal/domain"
)

type fakeRepository struct {
	added   []domain.Slug
	addErr  error
	removed []domain.Slug
}

func (r *fakeRepository) List(context.Context) ([]domain.Slug, error) { return r.added, nil }

func (r *fakeRepository) Add(_ context.Context, slug domain.Slug) error {
	if r.addErr != nil {
		return r.addErr
	}
	r.added = append(r.added, slug)
	return nil
}

func (r *fakeRepository) Remove(_ context.Context, slug domain.Slug) error {
	r.removed = append(r.removed, slug)
	return nil
}

type fakeChecker struct{ err error }

func (c fakeChecker) Exists(context.Context, domain.Slug) error { return c.err }

var goSlug = domain.Slug{Owner: "golang", Repo: "go"}

func TestSubscribeAddsCheckedRepository(t *testing.T) {
	repository := &fakeRepository{}

	if err := NewSubscriptions(repository, fakeChecker{}).Subscribe(context.Background(), goSlug); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(repository.added) != 1 {
		t.Fatalf("repository was not added: %v", repository.added)
	}
}

func TestSubscribeRejectsInvalidSlug(t *testing.T) {
	err := NewSubscriptions(&fakeRepository{}, fakeChecker{}).Subscribe(context.Background(), domain.Slug{Owner: "golang"})

	if !errors.Is(err, domain.ErrInvalidSlug) {
		t.Fatalf("got %v, want ErrInvalidSlug", err)
	}
}

func TestSubscribeDoesNotStoreMissingRepository(t *testing.T) {
	repository := &fakeRepository{}
	checker := fakeChecker{err: domain.ErrRepositoryNotFound}

	err := NewSubscriptions(repository, checker).Subscribe(context.Background(), goSlug)

	if !errors.Is(err, domain.ErrRepositoryNotFound) {
		t.Fatalf("got %v, want ErrRepositoryNotFound", err)
	}
	if len(repository.added) != 0 {
		t.Fatal("missing repository must not be stored")
	}
}

func TestSubscribePassesDuplicateError(t *testing.T) {
	repository := &fakeRepository{addErr: domain.ErrSubscriptionExists}

	err := NewSubscriptions(repository, fakeChecker{}).Subscribe(context.Background(), goSlug)

	if !errors.Is(err, domain.ErrSubscriptionExists) {
		t.Fatalf("got %v, want ErrSubscriptionExists", err)
	}
}

func TestUnsubscribeRejectsInvalidSlug(t *testing.T) {
	repository := &fakeRepository{}

	err := NewSubscriptions(repository, fakeChecker{}).Unsubscribe(context.Background(), domain.Slug{Repo: "go"})

	if !errors.Is(err, domain.ErrInvalidSlug) {
		t.Fatalf("got %v, want ErrInvalidSlug", err)
	}
	if len(repository.removed) != 0 {
		t.Fatal("invalid slug must not reach the repository")
	}
}
