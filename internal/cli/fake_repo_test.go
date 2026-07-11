package cli

import (
	"bytes"
	"context"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/carloslimasis/skald/internal/model"
)

// fakeRepo is an in-memory model.Repository used to exercise the command tree
// without touching the real SQLite store.
type fakeRepo struct {
	categories []model.CategoryInfo
	entries    map[int64]*model.Entry
	nextID     int64

	// createErr, when set, is returned by Create (to test error propagation).
	createErr error
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{entries: make(map[int64]*model.Entry)}
}

func (r *fakeRepo) Create(_ context.Context, e *model.Entry) error {
	if r.createErr != nil {
		return r.createErr
	}
	r.nextID++
	e.ID = r.nextID
	now := time.Now()
	e.CreatedAt = now
	e.UpdatedAt = now
	cp := *e
	r.entries[e.ID] = &cp
	return nil
}

func (r *fakeRepo) Get(_ context.Context, id int64) (*model.Entry, error) {
	e, ok := r.entries[id]
	if !ok {
		return nil, model.ErrNotFound
	}
	cp := *e
	return &cp, nil
}

func (r *fakeRepo) Update(_ context.Context, e *model.Entry) error {
	if _, ok := r.entries[e.ID]; !ok {
		return model.ErrNotFound
	}
	e.UpdatedAt = time.Now()
	cp := *e
	r.entries[e.ID] = &cp
	return nil
}

func (r *fakeRepo) Delete(_ context.Context, id int64) error {
	if _, ok := r.entries[id]; !ok {
		return model.ErrNotFound
	}
	delete(r.entries, id)
	return nil
}

func (r *fakeRepo) List(_ context.Context, f model.Filter) ([]model.Entry, error) {
	var out []model.Entry
	for _, e := range r.entries {
		if !matches(*e, f) {
			continue
		}
		out = append(out, *e)
	}
	// Newest OccurredAt first, stable by ID.
	sort.Slice(out, func(i, j int) bool {
		if !out[i].OccurredAt.Equal(out[j].OccurredAt) {
			return out[i].OccurredAt.After(out[j].OccurredAt)
		}
		return out[i].ID < out[j].ID
	})
	if f.Limit > 0 && len(out) > f.Limit {
		out = out[:f.Limit]
	}
	return out, nil
}

func (r *fakeRepo) Count(_ context.Context, f model.Filter) (int, error) {
	n := 0
	for _, e := range r.entries {
		if matches(*e, f) {
			n++
		}
	}
	return n, nil
}

func (r *fakeRepo) Stats(_ context.Context) (model.Stats, error) {
	s := model.Stats{
		ByCategory: make(map[model.Category]int),
		ByProject:  make(map[string]int),
		ByMonth:    make(map[string]int),
	}
	for _, e := range r.entries {
		s.Total++
		s.ByCategory[e.Category]++
		s.ByProject[e.Project]++
		s.ByMonth[e.OccurredAt.Format("2006-01")]++
		t := e.OccurredAt
		if s.FirstEntry == nil || t.Before(*s.FirstEntry) {
			ft := t
			s.FirstEntry = &ft
		}
		if s.LastEntry == nil || t.After(*s.LastEntry) {
			lt := t
			s.LastEntry = &lt
		}
	}
	s.CurrentStreak = 1
	s.LongestStreak = 1
	return s, nil
}

func (r *fakeRepo) Tags(_ context.Context) ([]model.Tag, error) {
	seen := make(map[string]bool)
	var tags []model.Tag
	for _, e := range r.entries {
		for _, t := range e.Tags {
			if !seen[t.Name] {
				seen[t.Name] = true
				tags = append(tags, model.Tag{Name: t.Name})
			}
		}
	}
	return tags, nil
}

func (r *fakeRepo) Close() error { return nil }

// In-memory category management for the fake repository.
func (r *fakeRepo) Categories(context.Context) ([]model.CategoryInfo, error) {
	if r.categories == nil {
		r.categories = model.DefaultCategories()
	}
	return append([]model.CategoryInfo(nil), r.categories...), nil
}

func (r *fakeRepo) CreateCategory(_ context.Context, info model.CategoryInfo) error {
	if r.categories == nil {
		r.categories = model.DefaultCategories()
	}
	if len(r.categories) >= model.MaxCategories {
		return model.ErrCategoryLimit
	}
	for _, ci := range r.categories {
		if ci.Slug == info.Slug {
			return model.ErrCategoryExists
		}
	}
	if info.Position <= 0 {
		info.Position = len(r.categories)
	}
	r.categories = append(r.categories, info)
	return nil
}

func (r *fakeRepo) UpdateCategory(_ context.Context, slug model.Category, updated model.CategoryInfo) error {
	if r.categories == nil {
		r.categories = model.DefaultCategories()
	}
	for i, ci := range r.categories {
		if ci.Slug != slug {
			continue
		}
		r.categories[i] = updated
		if updated.Slug != slug {
			for _, e := range r.entries {
				if e.Category == slug {
					e.Category = updated.Slug
				}
			}
		}
		return nil
	}
	return model.ErrCategoryNotFound
}

func (r *fakeRepo) DeleteCategory(_ context.Context, slug, reassign model.Category) error {
	if r.categories == nil {
		r.categories = model.DefaultCategories()
	}
	idx := -1
	for i, ci := range r.categories {
		if ci.Slug == slug {
			idx = i
		}
	}
	if idx < 0 {
		return model.ErrCategoryNotFound
	}
	inUse := 0
	for _, e := range r.entries {
		if e.Category == slug {
			inUse++
		}
	}
	if inUse > 0 && reassign == "" {
		return model.ErrCategoryInUse
	}
	for _, e := range r.entries {
		if e.Category == slug {
			e.Category = reassign
		}
	}
	r.categories = append(r.categories[:idx], r.categories[idx+1:]...)
	return nil
}

func matches(e model.Entry, f model.Filter) bool {
	if f.Query != "" {
		q := strings.ToLower(f.Query)
		if !strings.Contains(strings.ToLower(e.Title), q) &&
			!strings.Contains(strings.ToLower(e.Description), q) {
			return false
		}
	}
	if len(f.Categories) > 0 {
		ok := false
		for _, c := range f.Categories {
			if e.Category == c {
				ok = true
				break
			}
		}
		if !ok {
			return false
		}
	}
	if f.Project != "" && e.Project != f.Project {
		return false
	}
	for _, want := range f.Tags {
		found := false
		for _, have := range e.TagNames() {
			if have == want {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	if f.From != nil && e.OccurredAt.Before(*f.From) {
		return false
	}
	if f.To != nil && e.OccurredAt.After(*f.To) {
		return false
	}
	return true
}

// runCmd executes the root command with the given args, returning combined
// stdout/stderr output and any error.
func runCmd(repo model.Repository, args ...string) (string, error) {
	root := NewRootCmd(repo)
	var buf bytes.Buffer
	root.SetOut(&buf)
	root.SetErr(&buf)
	root.SetArgs(args)
	root.SetContext(context.Background())
	// Silence usage noise on error for clean assertions.
	err := executeSilently(root)
	return buf.String(), err
}

func executeSilently(root *cobra.Command) error {
	return root.Execute()
}
