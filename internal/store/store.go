// Package store provides a SQLite-backed implementation of model.Repository.
//
// It uses the pure-Go modernc.org/sqlite driver (no CGO) so skald can be
// cross-compiled freely. Full-text search is powered by SQLite's FTS5 module.
package store

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"

	_ "modernc.org/sqlite"

	"github.com/carloslimasis/skald/internal/model"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// timeLayout is the canonical on-disk representation for timestamps. Stored in
// UTC so lexicographic ordering matches chronological ordering.
const timeLayout = time.RFC3339Nano

// Store is a SQLite-backed model.Repository.
type Store struct {
	db *sql.DB
	// now supplies the current time; overridable in tests for streak logic.
	now func() time.Time
}

// compile-time assertion that Store satisfies the contract.
var _ model.Repository = (*Store)(nil)

// Open opens (creating if necessary) the SQLite database at dbPath, applies
// pragmas and migrations, and returns a ready Store. The parent directory is
// assumed to exist.
func Open(dbPath string) (*Store, error) {
	// Pragmas that must be set per-connection are passed via the DSN so the
	// pool applies them to every connection it opens.
	dsn := fmt.Sprintf("file:%s?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(ON)", dbPath)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("store: open %q: %w", dbPath, err)
	}

	s := &Store{db: db, now: time.Now}

	if err := s.migrate(context.Background()); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

// Close releases the underlying database handle.
func (s *Store) Close() error {
	return s.db.Close()
}

// migrate applies any embedded migration whose version is greater than the
// database's current PRAGMA user_version, tracking progress in user_version.
func (s *Store) migrate(ctx context.Context) error {
	entries, err := migrationsFS.ReadDir("migrations")
	if err != nil {
		return fmt.Errorf("store: read migrations: %w", err)
	}

	type migration struct {
		version int
		name    string
	}
	var migrations []migration
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".sql") {
			continue
		}
		// Filenames look like "0001_initial.sql"; the leading number is the
		// version.
		prefix := e.Name()
		if i := strings.IndexByte(prefix, '_'); i >= 0 {
			prefix = prefix[:i]
		} else {
			prefix = strings.TrimSuffix(prefix, ".sql")
		}
		v, err := strconv.Atoi(prefix)
		if err != nil {
			return fmt.Errorf("store: migration %q has no numeric version: %w", e.Name(), err)
		}
		migrations = append(migrations, migration{version: v, name: e.Name()})
	}
	sort.Slice(migrations, func(i, j int) bool { return migrations[i].version < migrations[j].version })

	var current int
	if err := s.db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&current); err != nil {
		return fmt.Errorf("store: read user_version: %w", err)
	}

	for _, m := range migrations {
		if m.version <= current {
			continue
		}
		body, err := migrationsFS.ReadFile(path.Join("migrations", m.name))
		if err != nil {
			return fmt.Errorf("store: read migration %q: %w", m.name, err)
		}
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, string(body)); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("store: apply migration %q: %w", m.name, err)
		}
		// PRAGMA user_version does not accept bound parameters.
		if _, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", m.version)); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("store: set user_version: %w", err)
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}

// parseTime decodes a stored timestamp, tolerating both nanosecond and second
// precision RFC3339 values.
func parseTime(s string) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return t, nil
	}
	return time.Parse(time.RFC3339, s)
}

// formatTime encodes a timestamp for storage, normalising to UTC.
func formatTime(t time.Time) string {
	return t.UTC().Format(timeLayout)
}
