package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/carloslimasis/skald/internal/i18n"
	"github.com/carloslimasis/skald/internal/model"
)

// categoryFiltered reports whether at least one category filter is active.
func (a *App) categoryFiltered() bool {
	for _, on := range a.catFilter {
		if on {
			return true
		}
	}
	return false
}

// visibleEntries returns the entries after applying the active category filter.
func (a *App) visibleEntries() []model.Entry {
	if !a.categoryFiltered() {
		return a.entries
	}
	out := make([]model.Entry, 0, len(a.entries))
	for _, e := range a.entries {
		if a.catFilter[e.Category] {
			out = append(out, e)
		}
	}
	return out
}

// refreshList repopulates the bubbles list from the currently visible entries,
// ordered by the active sort mode.
func (a *App) refreshList() tea.Cmd {
	return a.list.SetItems(toItems(a.orderedEntries(), a.theme))
}

// toggleCategory flips a category in the filter by its 1-based index (as shown
// in the filter bar) and refreshes the list.
func (a *App) toggleCategory(idx int) tea.Cmd {
	cats := model.AllCategories()
	if idx < 1 || idx > len(cats) {
		return nil
	}
	if a.catFilter == nil {
		a.catFilter = map[model.Category]bool{}
	}
	c := cats[idx-1]
	a.catFilter[c] = !a.catFilter[c]
	return a.refreshList()
}

// clearCategoryFilter removes every active category filter.
func (a *App) clearCategoryFilter() tea.Cmd {
	if !a.categoryFiltered() {
		return nil
	}
	a.catFilter = map[model.Category]bool{}
	return a.refreshList()
}

// filterBar renders the category filter chips shown under the top bar on the
// list view. It occupies exactly one line (blank on other views).
func (a *App) filterBar() string {
	if a.view != viewList || len(a.entries) == 0 {
		return ""
	}
	t := a.theme
	cats := model.AllCategories()

	// Active categories render as a filled pill in their signature colour;
	// inactive ones as a same-width "ghost" so the bar never reflows on toggle.
	// Short labels (first word) keep the whole bar within an 80-column terminal.
	ghost := lipgloss.NewStyle().Padding(0, 1).Foreground(t.Palette.Subtle)
	full := make([]string, 0, len(cats))
	for i, c := range cats {
		badge := t.Key.Render(fmt.Sprintf("%d", i+1))
		short := shortCategory(c)
		if a.catFilter[c] {
			full = append(full, badge+" "+t.Badge.Background(t.CategoryColor(c)).Render(short))
		} else {
			full = append(full, badge+" "+ghost.Render(short))
		}
	}
	row := strings.Join(full, t.Faint.Render("  "))
	if lipgloss.Width(row) <= a.width {
		return row
	}

	// Compact fallback for narrow terminals: number + on/off dot only.
	var b strings.Builder
	b.WriteString(t.Faint.Render(i18n.T("tui.categoriesShort") + " "))
	for i, c := range cats {
		b.WriteString(t.Key.Render(fmt.Sprintf("%d", i+1)))
		if a.catFilter[c] {
			b.WriteString(lipgloss.NewStyle().Foreground(t.CategoryColor(c)).Render("●"))
		} else {
			b.WriteString(t.Faint.Render("○"))
		}
		b.WriteString(" ")
	}
	return b.String()
}

// shortCategory returns a compact label for the filter bar: the part before
// the " & " in the full category label (e.g. "Entregas & Projetos" → "Entregas").
func shortCategory(c model.Category) string {
	label := c.Label()
	if i := strings.Index(label, " & "); i >= 0 {
		return label[:i]
	}
	return label
}

// noMatchState is shown when the category filter hides every entry.
func (a *App) noMatchState(w, h int) string {
	t := a.theme
	block := lipgloss.JoinVertical(
		lipgloss.Center,
		t.Faint.Render(i18n.T("tui.noMatch")),
		"",
		t.Key.Render("0")+t.Faint.Render(i18n.T("tui.noMatch.clear")),
	)
	return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, block)
}

// countLabel renders the top-bar count, reflecting the active category filter.
func (a *App) countLabel() string {
	if a.categoryFiltered() {
		return i18n.N("tui.countFiltered", len(a.visibleEntries()), map[string]any{"Total": len(a.entries)})
	}
	return listCountLabel(len(a.entries))
}
