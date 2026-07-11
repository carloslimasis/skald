package tui

import (
	"bytes"
	"context"
	"sort"
	"sync"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/exp/teatest"

	"github.com/carloslimasis/skald/internal/model"
)

// fakeRepo is a minimal in-memory model.Repository for tests.
type fakeRepo struct {
	mu      sync.Mutex
	entries map[int64]model.Entry
	nextID  int64
}

func newFakeRepo(seed ...model.Entry) *fakeRepo {
	r := &fakeRepo{entries: map[int64]model.Entry{}}
	for _, e := range seed {
		_ = r.Create(context.Background(), &e)
	}
	return r
}

func (r *fakeRepo) Create(_ context.Context, e *model.Entry) error {
	if err := e.Validate(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.nextID++
	e.ID = r.nextID
	e.CreatedAt = time.Now()
	e.UpdatedAt = e.CreatedAt
	r.entries[e.ID] = *e
	return nil
}

func (r *fakeRepo) Get(_ context.Context, id int64) (*model.Entry, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	e, ok := r.entries[id]
	if !ok {
		return nil, model.ErrNotFound
	}
	return &e, nil
}

func (r *fakeRepo) Update(_ context.Context, e *model.Entry) error {
	if err := e.Validate(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.entries[e.ID]; !ok {
		return model.ErrNotFound
	}
	e.UpdatedAt = time.Now()
	r.entries[e.ID] = *e
	return nil
}

func (r *fakeRepo) Delete(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.entries[id]; !ok {
		return model.ErrNotFound
	}
	delete(r.entries, id)
	return nil
}

func (r *fakeRepo) List(_ context.Context, _ model.Filter) ([]model.Entry, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]model.Entry, 0, len(r.entries))
	for _, e := range r.entries {
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].OccurredAt.After(out[j].OccurredAt) })
	return out, nil
}

func (r *fakeRepo) Count(_ context.Context, _ model.Filter) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.entries), nil
}

func (r *fakeRepo) Stats(_ context.Context) (model.Stats, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	s := model.Stats{
		ByCategory: map[model.Category]int{},
		ByProject:  map[string]int{},
		ByMonth:    map[string]int{},
	}
	for _, e := range r.entries {
		s.Total++
		s.ByCategory[e.Category]++
		s.ByProject[e.Project]++
	}
	return s, nil
}

func (r *fakeRepo) Tags(_ context.Context) ([]model.Tag, error) { return nil, nil }
func (r *fakeRepo) Close() error                                { return nil }

func (r *fakeRepo) Categories(context.Context) ([]model.CategoryInfo, error) {
	return model.DefaultCategories(), nil
}
func (r *fakeRepo) CreateCategory(context.Context, model.CategoryInfo) error { return nil }
func (r *fakeRepo) UpdateCategory(context.Context, model.Category, model.CategoryInfo) error {
	return nil
}
func (r *fakeRepo) DeleteCategory(context.Context, model.Category, model.Category) error { return nil }

var _ model.Repository = (*fakeRepo)(nil)

func sampleEntries() []model.Entry {
	return []model.Entry{
		{
			Title:       "Migrei o pipeline de CI",
			Description: "# Contexto\n\nReduzi o tempo de build.",
			OccurredAt:  time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC),
			Category:    model.CategoryDelivery,
			Project:     "Plataforma",
			Impact:      "40% mais rápido",
			Tags:        []model.Tag{{Name: "infra"}, {Name: "go"}},
		},
		{
			Title:      "Mentoria de dois juniores",
			OccurredAt: time.Date(2026, 4, 12, 0, 0, 0, 0, time.UTC),
			Category:   model.CategoryCollaboration,
		},
	}
}

// TestListViewRenders boots the app and asserts the list view renders a seeded
// entry title.
func TestListViewRenders(t *testing.T) {
	repo := newFakeRepo(sampleEntries()...)
	app := New(repo, nil)

	tm := teatest.NewTestModel(t, app, teatest.WithInitialTermSize(100, 40))

	teatest.WaitFor(t, tm.Output(), func(b []byte) bool {
		return bytes.Contains(b, []byte("Migrei o pipeline de CI")) &&
			bytes.Contains(b, []byte("skald"))
	}, teatest.WithDuration(3*time.Second))

	tm.Send(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	tm.WaitFinished(t, teatest.WithFinalTimeout(3*time.Second))
}

// TestExporterInvoked verifies the export preview calls the injected exporter.
func TestExporterInvoked(t *testing.T) {
	repo := newFakeRepo(sampleEntries()...)
	var called bool
	exporter := func(entries []model.Entry) (string, error) {
		called = true
		return "# Documento\n\nConteúdo exportado.", nil
	}
	app := New(repo, exporter)

	tm := teatest.NewTestModel(t, app, teatest.WithInitialTermSize(100, 40))
	teatest.WaitFor(t, tm.Output(), func(b []byte) bool {
		return bytes.Contains(b, []byte("Migrei o pipeline de CI"))
	}, teatest.WithDuration(3*time.Second))

	tm.Send(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	teatest.WaitFor(t, tm.Output(), func(b []byte) bool {
		return bytes.Contains(b, []byte("exportado"))
	}, teatest.WithDuration(3*time.Second))

	tm.Send(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	tm.WaitFinished(t, teatest.WithFinalTimeout(3*time.Second))

	if !called {
		t.Fatal("exporter was not invoked")
	}
}

// TestDashboardRenders opens the dashboard and asserts stats render.
func TestDashboardRenders(t *testing.T) {
	repo := newFakeRepo(sampleEntries()...)
	app := New(repo, nil)

	tm := teatest.NewTestModel(t, app, teatest.WithInitialTermSize(100, 40))
	teatest.WaitFor(t, tm.Output(), func(b []byte) bool {
		return bytes.Contains(b, []byte("Migrei o pipeline de CI"))
	}, teatest.WithDuration(3*time.Second))

	tm.Send(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	teatest.WaitFor(t, tm.Output(), func(b []byte) bool {
		return bytes.Contains(b, []byte("Por categoria"))
	}, teatest.WithDuration(3*time.Second))

	tm.Send(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	tm.WaitFinished(t, teatest.WithFinalTimeout(3*time.Second))
}

// TestParseHelpers covers the tag/link parsing used by the form.
func TestParseHelpers(t *testing.T) {
	tags := parseTags("go, infra , go, ,mentoria")
	if len(tags) != 3 {
		t.Fatalf("expected 3 unique tags, got %d: %+v", len(tags), tags)
	}

	links := parseLinks("PR #1 | https://ex.com/1\nhttps://ex.com/2\n\n")
	if len(links) != 2 {
		t.Fatalf("expected 2 links, got %d", len(links))
	}
	if links[0].Label != "PR #1" || links[0].URL != "https://ex.com/1" {
		t.Fatalf("unexpected first link: %+v", links[0])
	}
	if links[1].Label != "https://ex.com/2" {
		t.Fatalf("expected label to fall back to URL, got %+v", links[1])
	}
}
