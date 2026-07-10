package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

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

	// A fixed-width on/off dot precedes each label so the bar keeps a constant
	// width whether or not a category is active (no jarring reflow on toggle).
	full := make([]string, 0, len(cats))
	for i, c := range cats {
		badge := t.Key.Render(fmt.Sprintf("%d", i+1))
		if a.catFilter[c] {
			chip := lipgloss.NewStyle().Foreground(t.CategoryColor(c)).Bold(true).Render("● " + c.Label())
			full = append(full, badge+" "+chip)
		} else {
			full = append(full, badge+" "+t.Faint.Render("○ "+c.Label()))
		}
	}
	row := strings.Join(full, t.Faint.Render("  "))
	if lipgloss.Width(row) <= a.width {
		return row
	}

	// Compact fallback for narrow terminals: number + on/off dot only.
	var b strings.Builder
	b.WriteString(t.Faint.Render("Cat "))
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

// noMatchState is shown when the category filter hides every entry.
func (a *App) noMatchState(w, h int) string {
	t := a.theme
	block := lipgloss.JoinVertical(
		lipgloss.Center,
		t.Faint.Render("Nenhuma conquista nas categorias selecionadas."),
		"",
		t.Key.Render("0")+t.Faint.Render(" limpar filtro"),
	)
	return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, block)
}

// countLabel renders the top-bar count, reflecting the active category filter.
func (a *App) countLabel() string {
	if a.categoryFiltered() {
		return fmt.Sprintf("%d de %d conquistas", len(a.visibleEntries()), len(a.entries))
	}
	return listCountLabel(len(a.entries))
}
