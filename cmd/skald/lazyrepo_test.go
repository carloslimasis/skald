package main

import (
	"context"
	"errors"
	"testing"

	"github.com/carloslimasis/skald/internal/model"
)

// countingRepo is a stub Repository that records whether it was used.
type countingRepo struct{ lists int }

func (c *countingRepo) Create(context.Context, *model.Entry) error { return nil }
func (c *countingRepo) Get(context.Context, int64) (*model.Entry, error) {
	return nil, model.ErrNotFound
}
func (c *countingRepo) Update(context.Context, *model.Entry) error { return nil }
func (c *countingRepo) Delete(context.Context, int64) error        { return nil }
func (c *countingRepo) List(context.Context, model.Filter) ([]model.Entry, error) {
	c.lists++
	return nil, nil
}
func (c *countingRepo) Count(context.Context, model.Filter) (int, error) { return 0, nil }
func (c *countingRepo) Stats(context.Context) (model.Stats, error)       { return model.Stats{}, nil }
func (c *countingRepo) Tags(context.Context) ([]model.Tag, error)        { return nil, nil }
func (c *countingRepo) Close() error                                     { return nil }
func (c *countingRepo) Categories(context.Context) ([]model.CategoryInfo, error) {
	return model.DefaultCategories(), nil
}
func (c *countingRepo) CreateCategory(context.Context, model.CategoryInfo) error { return nil }
func (c *countingRepo) UpdateCategory(context.Context, model.Category, model.CategoryInfo) error {
	return nil
}
func (c *countingRepo) DeleteCategory(context.Context, model.Category, model.Category) error {
	return nil
}

func TestLazyRepoOpensOnlyOnUse(t *testing.T) {
	opened := 0
	backing := &countingRepo{}
	l := newLazyRepo(func() (model.Repository, error) {
		opened++
		return backing, nil
	})

	// No method call yet: never opened, Close is a no-op.
	if opened != 0 {
		t.Fatalf("opened before use: %d", opened)
	}
	if err := l.Close(); err != nil {
		t.Fatalf("Close before open: %v", err)
	}
	if opened != 0 {
		t.Fatalf("Close opened the repo: %d", opened)
	}

	// First real use opens exactly once and delegates.
	if _, err := l.List(context.Background(), model.Filter{}); err != nil {
		t.Fatal(err)
	}
	if _, err := l.List(context.Background(), model.Filter{}); err != nil {
		t.Fatal(err)
	}
	if opened != 1 {
		t.Fatalf("expected 1 open, got %d", opened)
	}
	if backing.lists != 2 {
		t.Fatalf("expected 2 delegated List calls, got %d", backing.lists)
	}
}

func TestLazyRepoOpenError(t *testing.T) {
	want := errors.New("boom")
	l := newLazyRepo(func() (model.Repository, error) { return nil, want })
	if _, err := l.List(context.Background(), model.Filter{}); !errors.Is(err, want) {
		t.Fatalf("List err = %v, want %v", err, want)
	}
	if err := l.Close(); err != nil {
		t.Fatalf("Close after failed open: %v", err)
	}
}
