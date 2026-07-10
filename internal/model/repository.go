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

	// Close releases underlying resources.
	Close() error
}
