// Package model defines skald's domain types and the Repository contract.
//
// It deliberately has no dependency on the storage engine (SQLite) or any UI
// layer, so the CLI, TUI, and export tracks can be developed in parallel
// against these types and the Repository interface.
package model

import (
	"errors"
	"strings"
	"time"
)

// Category classifies the kind of achievement an entry represents.
type Category string

const (
	CategoryDelivery      Category = "delivery"      // Entregas & Projetos
	CategoryImpact        Category = "impact"        // Impacto & Métricas
	CategoryLearning      Category = "learning"      // Aprendizado & Skills
	CategoryCollaboration Category = "collaboration" // Colaboração & Liderança
)

// AllCategories returns the active categories (built-in or user-managed) in
// display order.
func AllCategories() []Category {
	infos := Categories()
	out := make([]Category, len(infos))
	for i, ci := range infos {
		out[i] = ci.Slug
	}
	return out
}

// Valid reports whether c is part of the active category set.
func (c Category) Valid() bool {
	_, ok := lookup(c)
	return ok
}

// Label returns the human-readable name for the category, falling back to the
// raw slug for categories no longer in the active set.
func (c Category) Label() string {
	if ci, ok := lookup(c); ok {
		return ci.DisplayLabel()
	}
	return string(c)
}

// ParseCategory resolves a (case-insensitive) string into a Category. Both
// canonical slugs (delivery, impact, ...) and each category's aliases (the
// built-in ones are pt-BR: entrega, impacto, ...) are accepted.
func ParseCategory(s string) (Category, error) {
	norm := strings.ToLower(strings.TrimSpace(s))
	if c, ok := resolveAlias(norm); ok {
		return c, nil
	}
	c := Category(norm)
	if !c.Valid() {
		return "", ErrInvalidCategory
	}
	return c, nil
}

// Tag is a free-form label attached to entries (many-to-many).
type Tag struct {
	ID   int64
	Name string
}

// Link is a piece of supporting evidence for an entry.
type Link struct {
	ID    int64
	Label string
	URL   string
}

// Entry is a single achievement recorded in the brag document.
type Entry struct {
	ID          int64
	Title       string
	Description string // free-form Markdown
	OccurredAt  time.Time
	Category    Category
	Impact      string // measurable result / outcome
	Project     string
	Tags        []Tag
	Links       []Link
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Domain validation errors.
var (
	ErrEmptyTitle      = errors.New("entry: title is required")
	ErrInvalidCategory = errors.New("entry: invalid category")
	ErrNotFound        = errors.New("entry: not found")

	ErrCategoryExists   = errors.New("category: already exists")
	ErrCategoryNotFound = errors.New("category: not found")
	ErrCategoryInUse    = errors.New("category: in use by entries")
	ErrCategoryLimit    = errors.New("category: limit reached")
)

// MaxCategories bounds the category set: the TUI filter hotkeys are 1–9.
const MaxCategories = 9

// Validate checks the required invariants of an entry before persistence.
func (e *Entry) Validate() error {
	if strings.TrimSpace(e.Title) == "" {
		return ErrEmptyTitle
	}
	if !e.Category.Valid() {
		return ErrInvalidCategory
	}
	return nil
}

// TagNames returns the entry's tag names, preserving order.
func (e *Entry) TagNames() []string {
	names := make([]string, len(e.Tags))
	for i, t := range e.Tags {
		names[i] = t.Name
	}
	return names
}
