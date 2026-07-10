package store

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/carloslimasis/skald/internal/model"
)

// newTestStore opens a fresh Store backed by a temp-dir database.
func newTestStore(t *testing.T) *Store {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "skald.db")
	s, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func mustTime(t *testing.T, s string) time.Time {
	t.Helper()
	tm, err := time.Parse("2006-01-02", s)
	if err != nil {
		t.Fatalf("parse time %q: %v", s, err)
	}
	return tm
}

// sampleEntry returns a minimal valid entry.
func sampleEntry() *model.Entry {
	return &model.Entry{
		Title:       "Shipped the thing",
		Description: "Delivered a big feature",
		OccurredAt:  time.Date(2025, 3, 1, 12, 0, 0, 0, time.UTC),
		Category:    model.CategoryDelivery,
		Impact:      "reduced latency 40%",
		Project:     "atlas",
		Tags:        []model.Tag{{Name: "go"}, {Name: "backend"}},
		Links:       []model.Link{{Label: "PR", URL: "https://example.com/pr/1"}},
	}
}

func TestOpenIsIdempotent(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "skald.db")
	s1, err := Open(dbPath)
	if err != nil {
		t.Fatalf("first Open: %v", err)
	}
	if err := s1.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	// Re-open the same file: migrations must apply idempotently.
	s2, err := Open(dbPath)
	if err != nil {
		t.Fatalf("second Open: %v", err)
	}
	defer s2.Close()

	var version int
	if err := s2.db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		t.Fatalf("user_version: %v", err)
	}
	if version != 1 {
		t.Fatalf("user_version = %d, want 1", version)
	}
}

func TestCreateAndGet(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	e := sampleEntry()
	if err := s.Create(ctx, e); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if e.ID == 0 {
		t.Fatal("Create did not populate ID")
	}
	if e.CreatedAt.IsZero() || e.UpdatedAt.IsZero() {
		t.Fatal("Create did not populate timestamps")
	}
	for i, tag := range e.Tags {
		if tag.ID == 0 {
			t.Fatalf("tag %d not populated with ID", i)
		}
	}
	if e.Links[0].ID == 0 {
		t.Fatal("link ID not populated")
	}

	got, err := s.Get(ctx, e.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.Title != e.Title || got.Impact != e.Impact || got.Project != e.Project {
		t.Fatalf("Get returned mismatched entry: %+v", got)
	}
	if !got.OccurredAt.Equal(e.OccurredAt) {
		t.Fatalf("OccurredAt mismatch: got %v want %v", got.OccurredAt, e.OccurredAt)
	}
	if len(got.Tags) != 2 {
		t.Fatalf("got %d tags, want 2", len(got.Tags))
	}
	if len(got.Links) != 1 || got.Links[0].URL != "https://example.com/pr/1" {
		t.Fatalf("links not loaded correctly: %+v", got.Links)
	}
}

func TestGetNotFound(t *testing.T) {
	s := newTestStore(t)
	if _, err := s.Get(context.Background(), 999); err != model.ErrNotFound {
		t.Fatalf("Get missing: got %v, want ErrNotFound", err)
	}
}

func TestCreateValidation(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	tests := []struct {
		name    string
		entry   *model.Entry
		wantErr error
	}{
		{"empty title", &model.Entry{Category: model.CategoryDelivery}, model.ErrEmptyTitle},
		{"bad category", &model.Entry{Title: "x", Category: "nope"}, model.ErrInvalidCategory},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := s.Create(ctx, tc.entry); err != tc.wantErr {
				t.Fatalf("got %v, want %v", err, tc.wantErr)
			}
		})
	}
}

func TestUpdate(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	e := sampleEntry()
	if err := s.Create(ctx, e); err != nil {
		t.Fatalf("Create: %v", err)
	}
	createdAt := e.CreatedAt

	e.Title = "Shipped it better"
	e.Category = model.CategoryImpact
	e.Tags = []model.Tag{{Name: "go"}, {Name: "sql"}} // dropped "backend", added "sql"
	e.Links = []model.Link{{Label: "Doc", URL: "https://example.com/doc"}}
	if err := s.Update(ctx, e); err != nil {
		t.Fatalf("Update: %v", err)
	}

	got, err := s.Get(ctx, e.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.Title != "Shipped it better" || got.Category != model.CategoryImpact {
		t.Fatalf("update not persisted: %+v", got)
	}
	if !got.CreatedAt.Equal(createdAt.UTC()) {
		t.Fatalf("CreatedAt changed on update: got %v want %v", got.CreatedAt, createdAt)
	}
	if len(got.Tags) != 2 {
		t.Fatalf("got %d tags, want 2", len(got.Tags))
	}
	names := got.TagNames()
	if names[0] != "go" || names[1] != "sql" {
		t.Fatalf("tags not replaced: %v", names)
	}
	if len(got.Links) != 1 || got.Links[0].Label != "Doc" {
		t.Fatalf("links not replaced: %+v", got.Links)
	}
}

func TestUpdateNotFound(t *testing.T) {
	s := newTestStore(t)
	e := sampleEntry()
	e.ID = 12345
	if err := s.Update(context.Background(), e); err != model.ErrNotFound {
		t.Fatalf("got %v, want ErrNotFound", err)
	}
}

func TestDelete(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	e := sampleEntry()
	if err := s.Create(ctx, e); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := s.Delete(ctx, e.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := s.Get(ctx, e.ID); err != model.ErrNotFound {
		t.Fatalf("entry still present after delete: %v", err)
	}
	if err := s.Delete(ctx, e.ID); err != model.ErrNotFound {
		t.Fatalf("second Delete: got %v, want ErrNotFound", err)
	}

	// Cascade: no orphaned entry_tags / links.
	var links, entryTags int
	_ = s.db.QueryRow("SELECT COUNT(*) FROM links").Scan(&links)
	_ = s.db.QueryRow("SELECT COUNT(*) FROM entry_tags").Scan(&entryTags)
	if links != 0 || entryTags != 0 {
		t.Fatalf("cascade failed: links=%d entry_tags=%d", links, entryTags)
	}
}

// seed inserts a batch of entries and returns them.
func seed(t *testing.T, s *Store, entries []*model.Entry) {
	t.Helper()
	for _, e := range entries {
		if err := s.Create(context.Background(), e); err != nil {
			t.Fatalf("seed Create %q: %v", e.Title, err)
		}
	}
}

func TestListFilters(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	entries := []*model.Entry{
		{Title: "Alpha migration", Description: "database work", OccurredAt: mustTime(t, "2025-01-10"), Category: model.CategoryDelivery, Project: "atlas", Tags: []model.Tag{{Name: "go"}, {Name: "db"}}},
		{Title: "Beta metrics", Description: "dashboards", OccurredAt: mustTime(t, "2025-02-15"), Category: model.CategoryImpact, Project: "atlas", Tags: []model.Tag{{Name: "go"}}},
		{Title: "Gamma workshop", Description: "taught a class", OccurredAt: mustTime(t, "2025-03-20"), Category: model.CategoryLearning, Project: "orion", Tags: []model.Tag{{Name: "db"}}},
		{Title: "Delta review", Description: "mentored peers", OccurredAt: mustTime(t, "2025-04-25"), Category: model.CategoryCollaboration, Project: "orion", Tags: []model.Tag{{Name: "go"}, {Name: "db"}}},
	}
	seed(t, s, entries)

	from := mustTime(t, "2025-02-01")
	to := mustTime(t, "2025-03-31")

	tests := []struct {
		name       string
		filter     model.Filter
		wantTitles []string // expected order
	}{
		{
			name:       "no filter defaults newest first",
			filter:     model.Filter{},
			wantTitles: []string{"Delta review", "Gamma workshop", "Beta metrics", "Alpha migration"},
		},
		{
			name:       "single category",
			filter:     model.Filter{Categories: []model.Category{model.CategoryImpact}},
			wantTitles: []string{"Beta metrics"},
		},
		{
			name:       "multiple categories IN",
			filter:     model.Filter{Categories: []model.Category{model.CategoryDelivery, model.CategoryLearning}},
			wantTitles: []string{"Gamma workshop", "Alpha migration"},
		},
		{
			name:       "project filter",
			filter:     model.Filter{Project: "orion"},
			wantTitles: []string{"Delta review", "Gamma workshop"},
		},
		{
			name:       "tags all-match",
			filter:     model.Filter{Tags: []string{"go", "db"}},
			wantTitles: []string{"Delta review", "Alpha migration"},
		},
		{
			name:       "single tag",
			filter:     model.Filter{Tags: []string{"db"}},
			wantTitles: []string{"Delta review", "Gamma workshop", "Alpha migration"},
		},
		{
			name:       "date range",
			filter:     model.Filter{From: &from, To: &to},
			wantTitles: []string{"Gamma workshop", "Beta metrics"},
		},
		{
			name:       "sort by title asc",
			filter:     model.Filter{SortBy: model.SortByTitle, SortDesc: false},
			wantTitles: []string{"Alpha migration", "Beta metrics", "Delta review", "Gamma workshop"},
		},
		{
			name:       "sort by date asc",
			filter:     model.Filter{SortBy: model.SortByDate, SortDesc: false},
			wantTitles: []string{"Alpha migration", "Beta metrics", "Gamma workshop", "Delta review"},
		},
		{
			name:       "limit and offset",
			filter:     model.Filter{SortBy: model.SortByDate, SortDesc: false, Limit: 2, Offset: 1},
			wantTitles: []string{"Beta metrics", "Gamma workshop"},
		},
		{
			name:       "combined category and project",
			filter:     model.Filter{Categories: []model.Category{model.CategoryCollaboration}, Project: "orion"},
			wantTitles: []string{"Delta review"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := s.List(ctx, tc.filter)
			if err != nil {
				t.Fatalf("List: %v", err)
			}
			var titles []string
			for _, e := range got {
				titles = append(titles, e.Title)
			}
			if !equalStrings(titles, tc.wantTitles) {
				t.Fatalf("titles = %v, want %v", titles, tc.wantTitles)
			}

			// Count must agree with List, ignoring paging.
			countFilter := tc.filter
			countFilter.Limit, countFilter.Offset = 0, 0
			full, _ := s.List(ctx, countFilter)
			n, err := s.Count(ctx, tc.filter)
			if err != nil {
				t.Fatalf("Count: %v", err)
			}
			if n != len(full) {
				t.Fatalf("Count = %d, want %d", n, len(full))
			}
		})
	}
}

func TestListFTSSearch(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	entries := []*model.Entry{
		{Title: "Optimized the database", Description: "reduced query time", OccurredAt: mustTime(t, "2025-01-01"), Category: model.CategoryImpact, Impact: "50% faster"},
		{Title: "Team offsite", Description: "planning session", OccurredAt: mustTime(t, "2025-02-01"), Category: model.CategoryCollaboration, Project: "database-team"},
		{Title: "Learned Rust", Description: "read the book", OccurredAt: mustTime(t, "2025-03-01"), Category: model.CategoryLearning},
	}
	seed(t, s, entries)

	tests := []struct {
		name  string
		query string
		want  int
	}{
		{"match title", "database", 2}, // title + project
		{"match description", "planning", 1},
		{"match impact", "faster", 1},
		{"no match", "kubernetes", 0},
		{"special chars are sanitized", `data"base OR *; --`, 0},
		{"multi-term AND", "reduced query", 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := s.List(ctx, model.Filter{Query: tc.query})
			if err != nil {
				t.Fatalf("List query %q: %v", tc.query, err)
			}
			if len(got) != tc.want {
				t.Fatalf("query %q returned %d, want %d", tc.query, len(got), tc.want)
			}
		})
	}
}

func TestFTSStaysInSyncOnUpdateAndDelete(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	e := &model.Entry{Title: "searchable widget", OccurredAt: mustTime(t, "2025-01-01"), Category: model.CategoryDelivery}
	if err := s.Create(ctx, e); err != nil {
		t.Fatalf("Create: %v", err)
	}
	// Update the title; old term should no longer match, new one should.
	e.Title = "renamed gadget"
	if err := s.Update(ctx, e); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if got, _ := s.List(ctx, model.Filter{Query: "widget"}); len(got) != 0 {
		t.Fatalf("stale FTS term still matches after update")
	}
	if got, _ := s.List(ctx, model.Filter{Query: "gadget"}); len(got) != 1 {
		t.Fatalf("new FTS term not indexed after update")
	}
	// Delete; nothing should match.
	if err := s.Delete(ctx, e.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if got, _ := s.List(ctx, model.Filter{Query: "gadget"}); len(got) != 0 {
		t.Fatalf("FTS row survived delete")
	}
}

func TestTags(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	seed(t, s, []*model.Entry{
		{Title: "A", OccurredAt: mustTime(t, "2025-01-01"), Category: model.CategoryDelivery, Tags: []model.Tag{{Name: "go"}, {Name: "db"}}},
		{Title: "B", OccurredAt: mustTime(t, "2025-01-02"), Category: model.CategoryDelivery, Tags: []model.Tag{{Name: "go"}, {Name: "api"}}},
	})
	tags, err := s.Tags(ctx)
	if err != nil {
		t.Fatalf("Tags: %v", err)
	}
	var names []string
	for _, tg := range tags {
		names = append(names, tg.Name)
	}
	// Deduplicated and sorted.
	if !equalStrings(names, []string{"api", "db", "go"}) {
		t.Fatalf("tags = %v, want [api db go]", names)
	}
}

func TestStats(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	seed(t, s, []*model.Entry{
		{Title: "A", OccurredAt: mustTime(t, "2025-01-05"), Category: model.CategoryDelivery, Project: "atlas"},
		{Title: "B", OccurredAt: mustTime(t, "2025-01-20"), Category: model.CategoryDelivery, Project: "atlas"},
		{Title: "C", OccurredAt: mustTime(t, "2025-02-10"), Category: model.CategoryImpact, Project: "orion"},
		{Title: "D", OccurredAt: mustTime(t, "2025-02-11"), Category: model.CategoryLearning},
	})

	st, err := s.Stats(ctx)
	if err != nil {
		t.Fatalf("Stats: %v", err)
	}
	if st.Total != 4 {
		t.Fatalf("Total = %d, want 4", st.Total)
	}
	if st.ByCategory[model.CategoryDelivery] != 2 || st.ByCategory[model.CategoryImpact] != 1 {
		t.Fatalf("ByCategory wrong: %v", st.ByCategory)
	}
	if st.ByProject["atlas"] != 2 || st.ByProject["orion"] != 1 {
		t.Fatalf("ByProject wrong: %v", st.ByProject)
	}
	if _, ok := st.ByProject[""]; ok {
		t.Fatal("empty project should not appear in ByProject")
	}
	if st.ByMonth["2025-01"] != 2 || st.ByMonth["2025-02"] != 2 {
		t.Fatalf("ByMonth wrong: %v", st.ByMonth)
	}
	if st.FirstEntry == nil || !st.FirstEntry.Equal(mustTime(t, "2025-01-05")) {
		t.Fatalf("FirstEntry wrong: %v", st.FirstEntry)
	}
	if st.LastEntry == nil || !st.LastEntry.Equal(mustTime(t, "2025-02-11")) {
		t.Fatalf("LastEntry wrong: %v", st.LastEntry)
	}
}

func TestStatsEmpty(t *testing.T) {
	s := newTestStore(t)
	st, err := s.Stats(context.Background())
	if err != nil {
		t.Fatalf("Stats: %v", err)
	}
	if st.Total != 0 || st.FirstEntry != nil || st.LastEntry != nil {
		t.Fatalf("empty stats wrong: %+v", st)
	}
	if st.CurrentStreak != 0 || st.LongestStreak != 0 {
		t.Fatalf("empty streaks should be 0")
	}
}

func TestStreaks(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	// Pin "now" so CurrentStreak is deterministic.
	now := time.Date(2025, 6, 30, 12, 0, 0, 0, time.UTC) // a Monday
	s.now = func() time.Time { return now }

	// Current week, last week, two weeks ago => current streak 3.
	// Then a gap, then a run of 4 consecutive weeks earlier => longest 4.
	occurred := []time.Time{
		now,                    // week 0
		now.AddDate(0, 0, -7),  // week -1
		now.AddDate(0, 0, -14), // week -2
		now.AddDate(0, 0, -42), // isolated (gap)
		now.AddDate(0, 0, -70), // run start
		now.AddDate(0, 0, -77), // run
		now.AddDate(0, 0, -84), // run
		now.AddDate(0, 0, -91), // run  -> 4 consecutive
	}
	var entries []*model.Entry
	for _, ot := range occurred {
		entries = append(entries, &model.Entry{
			Title:      "streak entry",
			OccurredAt: ot,
			Category:   model.CategoryDelivery,
		})
	}
	seed(t, s, entries)

	st, err := s.Stats(ctx)
	if err != nil {
		t.Fatalf("Stats: %v", err)
	}
	if st.CurrentStreak != 3 {
		t.Fatalf("CurrentStreak = %d, want 3", st.CurrentStreak)
	}
	if st.LongestStreak != 4 {
		t.Fatalf("LongestStreak = %d, want 4", st.LongestStreak)
	}
}

func TestCurrentStreakZeroWhenThisWeekEmpty(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	now := time.Date(2025, 6, 30, 12, 0, 0, 0, time.UTC)
	s.now = func() time.Time { return now }

	// Most recent entry was two weeks ago: current streak must be 0.
	seed(t, s, []*model.Entry{
		{Title: "old", OccurredAt: now.AddDate(0, 0, -14), Category: model.CategoryDelivery},
		{Title: "older", OccurredAt: now.AddDate(0, 0, -21), Category: model.CategoryDelivery},
	})
	st, err := s.Stats(ctx)
	if err != nil {
		t.Fatalf("Stats: %v", err)
	}
	if st.CurrentStreak != 0 {
		t.Fatalf("CurrentStreak = %d, want 0", st.CurrentStreak)
	}
	if st.LongestStreak != 2 {
		t.Fatalf("LongestStreak = %d, want 2", st.LongestStreak)
	}
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
