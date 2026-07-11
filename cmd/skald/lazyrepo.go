package main

import (
	"context"
	"sync"

	"github.com/carloslimasis/skald/internal/model"
)

// lazyRepo defers opening the underlying repository until the first method that
// actually needs it. Commands that never touch storage — completion, version,
// help — therefore never open the database. This matters especially for shell
// completion, whose `__complete` calls run on every keystroke.
type lazyRepo struct {
	open func() (model.Repository, error)

	once sync.Once
	repo model.Repository
	err  error
}

func newLazyRepo(open func() (model.Repository, error)) *lazyRepo {
	return &lazyRepo{open: open}
}

func (l *lazyRepo) ensure() (model.Repository, error) {
	l.once.Do(func() { l.repo, l.err = l.open() })
	return l.repo, l.err
}

func (l *lazyRepo) Create(ctx context.Context, e *model.Entry) error {
	r, err := l.ensure()
	if err != nil {
		return err
	}
	return r.Create(ctx, e)
}

func (l *lazyRepo) Get(ctx context.Context, id int64) (*model.Entry, error) {
	r, err := l.ensure()
	if err != nil {
		return nil, err
	}
	return r.Get(ctx, id)
}

func (l *lazyRepo) Update(ctx context.Context, e *model.Entry) error {
	r, err := l.ensure()
	if err != nil {
		return err
	}
	return r.Update(ctx, e)
}

func (l *lazyRepo) Delete(ctx context.Context, id int64) error {
	r, err := l.ensure()
	if err != nil {
		return err
	}
	return r.Delete(ctx, id)
}

func (l *lazyRepo) List(ctx context.Context, f model.Filter) ([]model.Entry, error) {
	r, err := l.ensure()
	if err != nil {
		return nil, err
	}
	return r.List(ctx, f)
}

func (l *lazyRepo) Count(ctx context.Context, f model.Filter) (int, error) {
	r, err := l.ensure()
	if err != nil {
		return 0, err
	}
	return r.Count(ctx, f)
}

func (l *lazyRepo) Stats(ctx context.Context) (model.Stats, error) {
	r, err := l.ensure()
	if err != nil {
		return model.Stats{}, err
	}
	return r.Stats(ctx)
}

func (l *lazyRepo) Tags(ctx context.Context) ([]model.Tag, error) {
	r, err := l.ensure()
	if err != nil {
		return nil, err
	}
	return r.Tags(ctx)
}

func (l *lazyRepo) Categories(ctx context.Context) ([]model.CategoryInfo, error) {
	r, err := l.ensure()
	if err != nil {
		return nil, err
	}
	return r.Categories(ctx)
}

func (l *lazyRepo) CreateCategory(ctx context.Context, info model.CategoryInfo) error {
	r, err := l.ensure()
	if err != nil {
		return err
	}
	return r.CreateCategory(ctx, info)
}

func (l *lazyRepo) UpdateCategory(ctx context.Context, slug model.Category, updated model.CategoryInfo) error {
	r, err := l.ensure()
	if err != nil {
		return err
	}
	return r.UpdateCategory(ctx, slug, updated)
}

func (l *lazyRepo) DeleteCategory(ctx context.Context, slug, reassign model.Category) error {
	r, err := l.ensure()
	if err != nil {
		return err
	}
	return r.DeleteCategory(ctx, slug, reassign)
}

// Close closes the underlying repository only if it was ever opened.
func (l *lazyRepo) Close() error {
	if l.repo != nil {
		return l.repo.Close()
	}
	return nil
}

var _ model.Repository = (*lazyRepo)(nil)
