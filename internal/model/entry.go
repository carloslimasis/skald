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

// AllCategories returns the built-in categories in display order.
func AllCategories() []Category {
	return []Category{
		CategoryDelivery,
		CategoryImpact,
		CategoryLearning,
		CategoryCollaboration,
	}
}

// Valid reports whether c is a known category.
func (c Category) Valid() bool {
	switch c {
	case CategoryDelivery, CategoryImpact, CategoryLearning, CategoryCollaboration:
		return true
	default:
		return false
	}
}

// Label returns a human-readable name for the category.
func (c Category) Label() string {
	switch c {
	case CategoryDelivery:
		return "Entregas & Projetos"
	case CategoryImpact:
		return "Impacto & Métricas"
	case CategoryLearning:
		return "Aprendizado & Skills"
	case CategoryCollaboration:
		return "Colaboração & Liderança"
	default:
		return string(c)
	}
}

// categoryAliases maps pt-BR names (as typed by users) to canonical categories.
var categoryAliases = map[string]Category{
	"entrega":     CategoryDelivery,
	"entregas":    CategoryDelivery,
	"impacto":     CategoryImpact,
	"aprendizado": CategoryLearning,
	"colaboração": CategoryCollaboration,
	"colaboracao": CategoryCollaboration,
}

// ParseCategory resolves a (case-insensitive) string into a Category. Both the
// canonical slugs (delivery, impact, ...) and pt-BR aliases (entrega,
// impacto, ...) are accepted.
func ParseCategory(s string) (Category, error) {
	norm := strings.ToLower(strings.TrimSpace(s))
	if c, ok := categoryAliases[norm]; ok {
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
)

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
