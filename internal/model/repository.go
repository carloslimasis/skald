package model

import (
	"context"
	"time"
)

// SortField enumerates the fields entries can be ordered by.
type SortField string

const (
	SortByDate    SortField = "date"    // OccurredAt
	SortByCreated SortField = "created" // CreatedAt
	SortByTitle   SortField = "title"
)

// Filter narrows and orders a listing/search of entries. The zero value is a
// valid "everything, newest first" filter.
type Filter struct {
	// Query is a full-text search term (FTS5). Empty means no text filter.
	Query string

	// Categories, when non-empty, restricts results to these categories.
	Categories []Category

	// Tags, when non-empty, restricts results to entries carrying all of them.
	Tags []string

	// Project, when non-empty, restricts results to a single project.
	Project string

	// From / To bound OccurredAt (inclusive). Nil means unbounded.
	From *time.Time
	To   *time.Time

	// Paging. Limit <= 0 means no limit.
	Limit  int
	Offset int

	// Ordering.
	SortBy   SortField
	SortDesc bool
}

// Stats is an aggregate view of the brag document, used by the dashboard.
type Stats struct {
	Total         int
	ByCategory    map[Category]int
	ByProject     map[string]int
	ByMonth       map[string]int // key: "2006-01"
	FirstEntry    *time.Time
	LastEntry     *time.Time
	CurrentStreak int // consecutive weeks with at least one entry
	LongestStreak int
}

// Repository is the persistence contract for the brag document. The concrete
// SQLite implementation lives in internal/store; the CLI, TUI, and export
// layers depend only on this interface.
type Repository interface {
	// Create inserts a new entry and populates its ID/timestamps.
	Create(ctx context.Context, e *Entry) error

	// Get returns the entry with the given ID, or ErrNotFound.
	Get(ctx context.Context, id int64) (*Entry, error)

	// Update persists changes to an existing entry.
	Update(ctx context.Context, e *Entry) error

	// Delete removes the entry with the given ID.
	Delete(ctx context.Context, id int64) error

	// List returns entries matching the filter.
	List(ctx context.Context, f Filter) ([]Entry, error)

	// Count returns how many entries match the filter (ignoring paging).
	Count(ctx context.Context, f Filter) (int, error)

	// Stats returns aggregate metrics across all entries.
	Stats(ctx context.Context) (Stats, error)

	// Tags returns all known tags.
	Tags(ctx context.Context) ([]Tag, error)

	// Categories returns the persisted category set in display order.
	Categories(ctx context.Context) ([]CategoryInfo, error)

	// CreateCategory adds a new category. Returns ErrCategoryExists when the
	// slug (or one of the aliases) is already taken, and ErrCategoryLimit when
	// the set is full (MaxCategories).
	CreateCategory(ctx context.Context, info CategoryInfo) error

	// UpdateCategory replaces the category identified by slug with updated.
	// A slug change cascades to every entry in the same transaction. Returns
	// ErrCategoryNotFound when slug is unknown.
	UpdateCategory(ctx context.Context, slug Category, updated CategoryInfo) error

	// DeleteCategory removes a category. When entries still use it, the call
	// fails with ErrCategoryInUse unless reassign names the category that
	// should absorb them.
	DeleteCategory(ctx context.Context, slug, reassign Category) error

	// Close releases underlying resources.
	Close() error
}
