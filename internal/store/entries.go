package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/carloslimasis/skald/internal/model"
)

// Create inserts a new entry along with its tags and links, populating the
// entry's ID and timestamps.
func (s *Store) Create(ctx context.Context, e *model.Entry) error {
	if err := e.Validate(); err != nil {
		return err
	}
	now := s.now().UTC()
	if e.CreatedAt.IsZero() {
		e.CreatedAt = now
	}
	e.UpdatedAt = now
	if e.OccurredAt.IsZero() {
		e.OccurredAt = now
	}

	return s.inTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx,
			`INSERT INTO entries (title, description, occurred_at, category, impact, project, created_at, updated_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			e.Title, e.Description, formatTime(e.OccurredAt), string(e.Category),
			e.Impact, e.Project, formatTime(e.CreatedAt), formatTime(e.UpdatedAt),
		)
		if err != nil {
			return fmt.Errorf("store: insert entry: %w", err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			return err
		}
		e.ID = id

		if err := replaceTags(ctx, tx, e); err != nil {
			return err
		}
		return replaceLinks(ctx, tx, e)
	})
}

// Get returns the entry with the given ID, or model.ErrNotFound.
func (s *Store) Get(ctx context.Context, id int64) (*model.Entry, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id, title, description, occurred_at, category, impact, project, created_at, updated_at
		 FROM entries WHERE id = ?`, id)
	e, err := scanEntry(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrNotFound
		}
		return nil, err
	}

	tagsByEntry, err := s.loadTags(ctx, []int64{id})
	if err != nil {
		return nil, err
	}
	linksByEntry, err := s.loadLinks(ctx, []int64{id})
	if err != nil {
		return nil, err
	}
	e.Tags = tagsByEntry[id]
	e.Links = linksByEntry[id]
	return e, nil
}

// Update persists changes to an existing entry, replacing its tags and links.
func (s *Store) Update(ctx context.Context, e *model.Entry) error {
	if err := e.Validate(); err != nil {
		return err
	}
	e.UpdatedAt = s.now().UTC()

	return s.inTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx,
			`UPDATE entries
			 SET title = ?, description = ?, occurred_at = ?, category = ?, impact = ?, project = ?, updated_at = ?
			 WHERE id = ?`,
			e.Title, e.Description, formatTime(e.OccurredAt), string(e.Category),
			e.Impact, e.Project, formatTime(e.UpdatedAt), e.ID,
		)
		if err != nil {
			return fmt.Errorf("store: update entry: %w", err)
		}
		n, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if n == 0 {
			return model.ErrNotFound
		}

		if _, err := tx.ExecContext(ctx, `DELETE FROM entry_tags WHERE entry_id = ?`, e.ID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM links WHERE entry_id = ?`, e.ID); err != nil {
			return err
		}
		if err := replaceTags(ctx, tx, e); err != nil {
			return err
		}
		return replaceLinks(ctx, tx, e)
	})
}

// Delete removes the entry with the given ID. Tags/links cascade.
func (s *Store) Delete(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM entries WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("store: delete entry: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return model.ErrNotFound
	}
	return nil
}

// List returns entries matching the filter, eager-loading tags and links.
func (s *Store) List(ctx context.Context, f model.Filter) ([]model.Entry, error) {
	where, args := buildWhere(f)
	query := `SELECT id, title, description, occurred_at, category, impact, project, created_at, updated_at
	          FROM entries` + where + orderClause(f) + limitClause(f, &args)

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("store: list entries: %w", err)
	}
	defer rows.Close()

	var entries []model.Entry
	var ids []int64
	for rows.Next() {
		e, err := scanEntry(rows)
		if err != nil {
			return nil, err
		}
		entries = append(entries, *e)
		ids = append(ids, e.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(entries) == 0 {
		return entries, nil
	}

	tagsByEntry, err := s.loadTags(ctx, ids)
	if err != nil {
		return nil, err
	}
	linksByEntry, err := s.loadLinks(ctx, ids)
	if err != nil {
		return nil, err
	}
	for i := range entries {
		entries[i].Tags = tagsByEntry[entries[i].ID]
		entries[i].Links = linksByEntry[entries[i].ID]
	}
	return entries, nil
}

// Count returns how many entries match the filter, ignoring paging.
func (s *Store) Count(ctx context.Context, f model.Filter) (int, error) {
	where, args := buildWhere(f)
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM entries`+where, args...).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("store: count entries: %w", err)
	}
	return n, nil
}

// Tags returns all known tags ordered by name.
func (s *Store) Tags(ctx context.Context) ([]model.Tag, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, name FROM tags ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("store: list tags: %w", err)
	}
	defer rows.Close()

	var tags []model.Tag
	for rows.Next() {
		var t model.Tag
		if err := rows.Scan(&t.ID, &t.Name); err != nil {
			return nil, err
		}
		tags = append(tags, t)
	}
	return tags, rows.Err()
}

// --- query building -------------------------------------------------------

// buildWhere assembles the WHERE clause and its args for a filter.
func buildWhere(f model.Filter) (string, []any) {
	var conds []string
	var args []any

	if q := strings.TrimSpace(f.Query); q != "" {
		conds = append(conds, `id IN (SELECT rowid FROM entries_fts WHERE entries_fts MATCH ?)`)
		args = append(args, ftsQuery(q))
	}

	if len(f.Categories) > 0 {
		placeholders := make([]string, len(f.Categories))
		for i, c := range f.Categories {
			placeholders[i] = "?"
			args = append(args, string(c))
		}
		conds = append(conds, `category IN (`+strings.Join(placeholders, ", ")+`)`)
	}

	if p := strings.TrimSpace(f.Project); p != "" {
		conds = append(conds, `project = ?`)
		args = append(args, p)
	}

	if len(f.Tags) > 0 {
		placeholders := make([]string, len(f.Tags))
		for i, t := range f.Tags {
			placeholders[i] = "?"
			args = append(args, t)
		}
		// Entry must carry ALL requested tags.
		conds = append(conds, `id IN (
			SELECT et.entry_id FROM entry_tags et
			JOIN tags t ON t.id = et.tag_id
			WHERE t.name IN (`+strings.Join(placeholders, ", ")+`)
			GROUP BY et.entry_id
			HAVING COUNT(DISTINCT t.name) = ?)`)
		args = append(args, len(f.Tags))
	}

	if f.From != nil {
		conds = append(conds, `occurred_at >= ?`)
		args = append(args, formatTime(*f.From))
	}
	if f.To != nil {
		conds = append(conds, `occurred_at <= ?`)
		args = append(args, formatTime(*f.To))
	}

	if len(conds) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(conds, " AND "), args
}

// orderClause maps the filter's sort options to SQL, defaulting to newest first.
func orderClause(f model.Filter) string {
	var col string
	switch f.SortBy {
	case model.SortByCreated:
		col = "created_at"
	case model.SortByTitle:
		col = "title"
	case model.SortByDate:
		col = "occurred_at"
	default:
		// Zero value: everything, newest first.
		return " ORDER BY occurred_at DESC, id DESC"
	}
	dir := "ASC"
	if f.SortDesc {
		dir = "DESC"
	}
	return fmt.Sprintf(" ORDER BY %s %s, id %s", col, dir, dir)
}

// limitClause appends LIMIT/OFFSET, growing args as needed.
func limitClause(f model.Filter, args *[]any) string {
	var b strings.Builder
	if f.Limit > 0 {
		b.WriteString(" LIMIT ?")
		*args = append(*args, f.Limit)
		if f.Offset > 0 {
			b.WriteString(" OFFSET ?")
			*args = append(*args, f.Offset)
		}
	} else if f.Offset > 0 {
		// SQLite requires a LIMIT for OFFSET; -1 means "no limit".
		b.WriteString(" LIMIT -1 OFFSET ?")
		*args = append(*args, f.Offset)
	}
	return b.String()
}

// ftsQuery sanitises a user search string into a safe FTS5 MATCH expression by
// wrapping each whitespace-delimited term in double quotes (escaping embedded
// quotes). Terms are implicitly AND-ed by FTS5.
func ftsQuery(q string) string {
	fields := strings.Fields(q)
	quoted := make([]string, 0, len(fields))
	for _, term := range fields {
		term = strings.ReplaceAll(term, `"`, `""`)
		quoted = append(quoted, `"`+term+`"`)
	}
	return strings.Join(quoted, " ")
}

// --- scanning & eager loading --------------------------------------------

// rowScanner is satisfied by both *sql.Row and *sql.Rows.
type rowScanner interface {
	Scan(dest ...any) error
}

func scanEntry(sc rowScanner) (*model.Entry, error) {
	var (
		e          model.Entry
		occurred   string
		created    string
		updated    string
		categoryDB string
	)
	if err := sc.Scan(&e.ID, &e.Title, &e.Description, &occurred, &categoryDB, &e.Impact, &e.Project, &created, &updated); err != nil {
		return nil, err
	}
	e.Category = model.Category(categoryDB)
	var err error
	if e.OccurredAt, err = parseTime(occurred); err != nil {
		return nil, fmt.Errorf("store: parse occurred_at: %w", err)
	}
	if e.CreatedAt, err = parseTime(created); err != nil {
		return nil, fmt.Errorf("store: parse created_at: %w", err)
	}
	if e.UpdatedAt, err = parseTime(updated); err != nil {
		return nil, fmt.Errorf("store: parse updated_at: %w", err)
	}
	return &e, nil
}

// loadTags returns tags grouped by entry ID for the given entries.
func (s *Store) loadTags(ctx context.Context, ids []int64) (map[int64][]model.Tag, error) {
	result := make(map[int64][]model.Tag, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	placeholders, args := inArgs(ids)
	rows, err := s.db.QueryContext(ctx,
		`SELECT et.entry_id, t.id, t.name
		 FROM entry_tags et JOIN tags t ON t.id = et.tag_id
		 WHERE et.entry_id IN (`+placeholders+`)
		 ORDER BY t.name`, args...)
	if err != nil {
		return nil, fmt.Errorf("store: load tags: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var entryID int64
		var t model.Tag
		if err := rows.Scan(&entryID, &t.ID, &t.Name); err != nil {
			return nil, err
		}
		result[entryID] = append(result[entryID], t)
	}
	return result, rows.Err()
}

// loadLinks returns links grouped by entry ID for the given entries.
func (s *Store) loadLinks(ctx context.Context, ids []int64) (map[int64][]model.Link, error) {
	result := make(map[int64][]model.Link, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	placeholders, args := inArgs(ids)
	rows, err := s.db.QueryContext(ctx,
		`SELECT entry_id, id, label, url FROM links
		 WHERE entry_id IN (`+placeholders+`)
		 ORDER BY id`, args...)
	if err != nil {
		return nil, fmt.Errorf("store: load links: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var entryID int64
		var l model.Link
		if err := rows.Scan(&entryID, &l.ID, &l.Label, &l.URL); err != nil {
			return nil, err
		}
		result[entryID] = append(result[entryID], l)
	}
	return result, rows.Err()
}

// inArgs builds a "?, ?, ..." placeholder list and matching args from IDs.
func inArgs(ids []int64) (string, []any) {
	placeholders := make([]string, len(ids))
	args := make([]any, len(ids))
	for i, id := range ids {
		placeholders[i] = "?"
		args[i] = id
	}
	return strings.Join(placeholders, ", "), args
}

// --- tag & link persistence ----------------------------------------------

// replaceTags upserts the entry's tags by name and links them, populating IDs.
func replaceTags(ctx context.Context, tx *sql.Tx, e *model.Entry) error {
	for i := range e.Tags {
		name := strings.TrimSpace(e.Tags[i].Name)
		if name == "" {
			continue
		}
		if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO tags (name) VALUES (?)`, name); err != nil {
			return fmt.Errorf("store: upsert tag: %w", err)
		}
		var tagID int64
		if err := tx.QueryRowContext(ctx, `SELECT id FROM tags WHERE name = ?`, name).Scan(&tagID); err != nil {
			return fmt.Errorf("store: resolve tag id: %w", err)
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT OR IGNORE INTO entry_tags (entry_id, tag_id) VALUES (?, ?)`, e.ID, tagID); err != nil {
			return fmt.Errorf("store: link tag: %w", err)
		}
		e.Tags[i].ID = tagID
		e.Tags[i].Name = name
	}
	return nil
}

// replaceLinks inserts the entry's links, populating their IDs.
func replaceLinks(ctx context.Context, tx *sql.Tx, e *model.Entry) error {
	for i := range e.Links {
		res, err := tx.ExecContext(ctx,
			`INSERT INTO links (entry_id, label, url) VALUES (?, ?, ?)`,
			e.ID, e.Links[i].Label, e.Links[i].URL)
		if err != nil {
			return fmt.Errorf("store: insert link: %w", err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			return err
		}
		e.Links[i].ID = id
	}
	return nil
}

// inTx runs fn inside a transaction, committing on success and rolling back on
// error or panic.
func (s *Store) inTx(ctx context.Context, fn func(*sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p)
		}
	}()
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}
