package model

import (
	"sort"
	"strings"
	"sync"
)

// CategoryInfo describes one category of the brag document: its canonical
// slug, human label, display position and the alternate names users may type.
type CategoryInfo struct {
	Slug     Category
	Label    string
	Position int
	Aliases  []string
}

// DefaultCategories returns the built-in category set skald ships with. It is
// used when no repository-backed set has been loaded (fresh installs, tests).
func DefaultCategories() []CategoryInfo {
	return []CategoryInfo{
		{Slug: CategoryDelivery, Label: "Entregas & Projetos", Position: 0, Aliases: []string{"entrega", "entregas"}},
		{Slug: CategoryImpact, Label: "Impacto & Métricas", Position: 1, Aliases: []string{"impacto"}},
		{Slug: CategoryLearning, Label: "Aprendizado & Skills", Position: 2, Aliases: []string{"aprendizado"}},
		{Slug: CategoryCollaboration, Label: "Colaboração & Liderança", Position: 3, Aliases: []string{"colaboração", "colaboracao"}},
	}
}

// registry is the process-wide category set. It defaults to the built-in
// categories and is replaced by the repository-backed set on first use when a
// loader is installed (see SetLoader). Guarded by a mutex because the TUI
// reads it from asynchronous commands.
var registry = struct {
	sync.RWMutex
	infos   []CategoryInfo
	bySlug  map[Category]CategoryInfo
	byAlias map[string]Category
	loader  func() ([]CategoryInfo, error)
	loaded  bool
}{}

func init() {
	setRegistry(DefaultCategories())
}

// setRegistry indexes and installs infos as the active set.
func setRegistry(infos []CategoryInfo) {
	sorted := append([]CategoryInfo(nil), infos...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Position < sorted[j].Position })

	bySlug := make(map[Category]CategoryInfo, len(sorted))
	byAlias := make(map[string]Category)
	for _, ci := range sorted {
		bySlug[ci.Slug] = ci
		for _, a := range ci.Aliases {
			byAlias[strings.ToLower(a)] = ci.Slug
		}
	}

	registry.Lock()
	registry.infos = sorted
	registry.bySlug = bySlug
	registry.byAlias = byAlias
	registry.Unlock()
}

// SetCategoryLoader installs a function that provides the persisted category
// set. It is invoked lazily, at most once, on the first category lookup — so
// commands that never touch categories (completion, version, help) never
// trigger it. Loading errors fall back to the current (default) set.
func SetCategoryLoader(load func() ([]CategoryInfo, error)) {
	registry.Lock()
	registry.loader = load
	registry.loaded = false
	registry.Unlock()
}

// ReloadCategories forces the loader to run again on the next lookup (used
// after category mutations so the same process sees fresh data).
func ReloadCategories() {
	registry.Lock()
	registry.loaded = false
	registry.Unlock()
}

// ensureLoaded runs the installed loader once, replacing the registry when it
// succeeds.
func ensureLoaded() {
	registry.RLock()
	loaded, loader := registry.loaded, registry.loader
	registry.RUnlock()
	if loaded || loader == nil {
		return
	}

	registry.Lock()
	registry.loaded = true
	registry.Unlock()

	if infos, err := loader(); err == nil && len(infos) > 0 {
		setRegistry(infos)
	}
}

// Categories returns the active category set in display order.
func Categories() []CategoryInfo {
	ensureLoaded()
	registry.RLock()
	defer registry.RUnlock()
	return append([]CategoryInfo(nil), registry.infos...)
}

// lookup returns the info for a slug, if present.
func lookup(c Category) (CategoryInfo, bool) {
	ensureLoaded()
	registry.RLock()
	defer registry.RUnlock()
	ci, ok := registry.bySlug[c]
	return ci, ok
}

// resolveAlias maps a normalized alias to its category.
func resolveAlias(s string) (Category, bool) {
	ensureLoaded()
	registry.RLock()
	defer registry.RUnlock()
	c, ok := registry.byAlias[s]
	return c, ok
}
