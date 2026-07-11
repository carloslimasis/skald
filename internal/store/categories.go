package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/carloslimasis/skald/internal/model"
)

// Categories returns the persisted category set ordered by position.
func (s *Store) Categories(ctx context.Context) ([]model.CategoryInfo, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT slug, label, position, aliases FROM categories ORDER BY position, slug`)
	if err != nil {
		return nil, fmt.Errorf("store: list categories: %w", err)
	}
	defer rows.Close()

	var out []model.CategoryInfo
	for rows.Next() {
		var (
			ci      model.CategoryInfo
			slug    string
			aliases string
		)
		if err := rows.Scan(&slug, &ci.Label, &ci.Position, &aliases); err != nil {
			return nil, fmt.Errorf("store: scan category: %w", err)
		}
		ci.Slug = model.Category(slug)
		ci.Aliases = splitAliases(aliases)
		out = append(out, ci)
	}
	return out, rows.Err()
}

// CreateCategory adds a new category at the end of the display order (or at
// the requested position when info.Position is set explicitly).
func (s *Store) CreateCategory(ctx context.Context, info model.CategoryInfo) error {
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM categories`).Scan(&count); err != nil {
		return fmt.Errorf("store: count categories: %w", err)
	}
	if count >= model.MaxCategories {
		return model.ErrCategoryLimit
	}

	taken, err := s.categoryNameTaken(ctx, info, "")
	if err != nil {
		return err
	}
	if taken {
		return model.ErrCategoryExists
	}

	position := info.Position
	if position <= 0 {
		if err := s.db.QueryRowContext(ctx,
			`SELECT COALESCE(MAX(position)+1, 0) FROM categories`).Scan(&position); err != nil {
			return fmt.Errorf("store: next category position: %w", err)
		}
	}

	_, err = s.db.ExecContext(ctx,
		`INSERT INTO categories (slug, label, position, aliases) VALUES (?, ?, ?, ?)`,
		string(info.Slug), info.Label, position, joinAliases(info.Aliases))
	if err != nil {
		return fmt.Errorf("store: create category: %w", err)
	}
	return nil
}

// UpdateCategory replaces the category identified by slug. A slug change
// cascades to the entries that reference it, in one transaction.
func (s *Store) UpdateCategory(ctx context.Context, slug model.Category, updated model.CategoryInfo) error {
	if _, err := s.getCategory(ctx, slug); err != nil {
		return err
	}
	if updated.Slug != slug {
		taken, err := s.categoryNameTaken(ctx, updated, slug)
		if err != nil {
			return err
		}
		if taken {
			return model.ErrCategoryExists
		}
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: begin update category: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx,
		`UPDATE categories SET slug = ?, label = ?, position = ?, aliases = ? WHERE slug = ?`,
		string(updated.Slug), updated.Label, updated.Position, joinAliases(updated.Aliases), string(slug),
	); err != nil {
		return fmt.Errorf("store: update category: %w", err)
	}
	if updated.Slug != slug {
		if _, err := tx.ExecContext(ctx,
			`UPDATE entries SET category = ? WHERE category = ?`,
			string(updated.Slug), string(slug),
		); err != nil {
			return fmt.Errorf("store: cascade category rename: %w", err)
		}
	}
	return tx.Commit()
}

// DeleteCategory removes a category, reassigning its entries when asked to.
func (s *Store) DeleteCategory(ctx context.Context, slug, reassign model.Category) error {
	if _, err := s.getCategory(ctx, slug); err != nil {
		return err
	}
	if reassign != "" {
		if _, err := s.getCategory(ctx, reassign); err != nil {
			return err
		}
	}

	var inUse int
	if err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM entries WHERE category = ?`, string(slug)).Scan(&inUse); err != nil {
		return fmt.Errorf("store: count category usage: %w", err)
	}
	if inUse > 0 && reassign == "" {
		return model.ErrCategoryInUse
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: begin delete category: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if inUse > 0 {
		if _, err := tx.ExecContext(ctx,
			`UPDATE entries SET category = ? WHERE category = ?`,
			string(reassign), string(slug),
		); err != nil {
			return fmt.Errorf("store: reassign entries: %w", err)
		}
	}
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM categories WHERE slug = ?`, string(slug)); err != nil {
		return fmt.Errorf("store: delete category: %w", err)
	}
	return tx.Commit()
}

// getCategory fetches one category or returns model.ErrCategoryNotFound.
func (s *Store) getCategory(ctx context.Context, slug model.Category) (model.CategoryInfo, error) {
	var (
		ci      model.CategoryInfo
		raw     string
		aliases string
	)
	err := s.db.QueryRowContext(ctx,
		`SELECT slug, label, position, aliases FROM categories WHERE slug = ?`,
		string(slug)).Scan(&raw, &ci.Label, &ci.Position, &aliases)
	if errors.Is(err, sql.ErrNoRows) {
		return model.CategoryInfo{}, model.ErrCategoryNotFound
	}
	if err != nil {
		return model.CategoryInfo{}, fmt.Errorf("store: get category: %w", err)
	}
	ci.Slug = model.Category(raw)
	ci.Aliases = splitAliases(aliases)
	return ci, nil
}

// categoryNameTaken reports whether info's slug or aliases collide with any
// category other than exclude.
func (s *Store) categoryNameTaken(ctx context.Context, info model.CategoryInfo, exclude model.Category) (bool, error) {
	existing, err := s.Categories(ctx)
	if err != nil {
		return false, err
	}
	names := map[string]bool{strings.ToLower(string(info.Slug)): true}
	for _, a := range info.Aliases {
		names[strings.ToLower(a)] = true
	}
	for _, ci := range existing {
		if ci.Slug == exclude {
			continue
		}
		if names[strings.ToLower(string(ci.Slug))] {
			return true, nil
		}
		for _, a := range ci.Aliases {
			if names[strings.ToLower(a)] {
				return true, nil
			}
		}
	}
	return false, nil
}

func splitAliases(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func joinAliases(aliases []string) string {
	out := make([]string, 0, len(aliases))
	for _, a := range aliases {
		if a = strings.TrimSpace(a); a != "" {
			out = append(out, a)
		}
	}
	return strings.Join(out, ",")
}
