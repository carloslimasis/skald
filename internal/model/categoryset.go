package model

import (
	"sort"
	"strings"
	"sync"

	"github.com/carloslimasis/skald/internal/i18n"
)

// CategoryInfo describes one category of the brag document: its canonical
// slug, human label, display position and the alternate names users may type.
type CategoryInfo struct {
	Slug     Category
	Label    string
	Position int
	Aliases  []string
}

// builtin describes a category skald ships with: the catalog id for its
// label, and every label the seed has ever written for it. The seeded labels
// let DisplayLabel tell an untouched category (translate it) from one the user
// renamed (show their text verbatim).
type builtin struct {
	key   string
	seeds []string
}

var builtins = map[Category]builtin{
	CategoryDelivery:      {"category.delivery", []string{"Entregas & Projetos", "Delivery & Projects"}},
	CategoryImpact:        {"category.impact", []string{"Impacto & Métricas", "Impact & Metrics"}},
	CategoryLearning:      {"category.learning", []string{"Aprendizado & Skills", "Learning & Skills"}},
	CategoryCollaboration: {"category.collaboration", []string{"Colaboração & Liderança", "Collaboration & Leadership"}},
}

// DisplayLabel is the label to show the user: the localized one for a built-in
// category the user has not renamed, otherwise whatever they set.
func (ci CategoryInfo) DisplayLabel() string { return ci.DisplayLabelWith(nil) }

// DisplayLabelWith is DisplayLabel rendered by an explicit Printer, so an
// exported document can name categories in its own language. A nil Printer
// uses the interface language.
func (ci CategoryInfo) DisplayLabelWith(p *i18n.Printer) string {
	if p == nil {
		p = i18n.Default()
	}
	b, ok := builtins[ci.Slug]
	if !ok {
		return ci.Label
	}
	if ci.Label == "" {
		return p.T(b.key)
	}
	for _, seeded := range b.seeds {
		if ci.Label == seeded {
			return p.T(b.key)
		}
	}
	return ci.Label
}

// LabelWith is Label rendered by an explicit Printer.
func (c Category) LabelWith(p *i18n.Printer) string {
	if ci, ok := lookup(c); ok {
		return ci.DisplayLabelWith(p)
	}
	return string(c)
}

// DefaultCategories returns the built-in category set skald ships with. It is
// used when no repository-backed set has been loaded (fresh installs, tests).
// Aliases carry every language's spellings so "-c entrega" keeps working on an
// English interface and vice versa.
func DefaultCategories() []CategoryInfo {
	return []CategoryInfo{
		{Slug: CategoryDelivery, Label: i18n.T("category.delivery"), Position: 0, Aliases: []string{"entrega", "entregas", "delivery"}},
		{Slug: CategoryImpact, Label: i18n.T("category.impact"), Position: 1, Aliases: []string{"impacto", "impact"}},
		{Slug: CategoryLearning, Label: i18n.T("category.learning"), Position: 2, Aliases: []string{"aprendizado", "learning"}},
		{Slug: CategoryCollaboration, Label: i18n.T("category.collaboration"), Position: 3, Aliases: []string{"colaboração", "colaboracao", "collaboration"}},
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
