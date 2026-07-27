package tui

import (
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/carloslimasis/skald/internal/i18n"
	"github.com/carloslimasis/skald/internal/model"
)

// Sort modes cycled by the list's "ordenar" key, in order.
const (
	sortDateDesc  = iota // newest first (default)
	sortDateAsc          // oldest first
	sortTitleAsc         // A–Z
	sortTitleDesc        // Z–A
	sortModeCount
)

// cycleSort advances to the next sort mode and re-renders the list.
func (a *App) cycleSort() tea.Cmd {
	a.sortMode = (a.sortMode + 1) % sortModeCount
	return a.refreshList()
}

// orderedEntries returns the visible entries sorted by the active sort mode.
// It sorts a copy so the underlying slice order is never mutated.
func (a *App) orderedEntries() []model.Entry {
	out := append([]model.Entry(nil), a.visibleEntries()...)
	switch a.sortMode {
	case sortDateAsc:
		sort.SliceStable(out, func(i, j int) bool { return out[i].OccurredAt.Before(out[j].OccurredAt) })
	case sortTitleAsc:
		sort.SliceStable(out, func(i, j int) bool { return lessTitle(out[i], out[j]) })
	case sortTitleDesc:
		sort.SliceStable(out, func(i, j int) bool { return lessTitle(out[j], out[i]) })
	default: // sortDateDesc
		sort.SliceStable(out, func(i, j int) bool { return out[i].OccurredAt.After(out[j].OccurredAt) })
	}
	return out
}

// lessTitle compares titles case-insensitively for a natural A–Z ordering.
func lessTitle(a, b model.Entry) bool {
	return strings.ToLower(a.Title) < strings.ToLower(b.Title)
}

// sortLabel is the short indicator shown in the top bar on the list view.
func (a *App) sortLabel() string {
	switch a.sortMode {
	case sortDateAsc:
		return i18n.T("tui.sort.dateAsc")
	case sortTitleAsc:
		return i18n.T("tui.sort.titleAsc")
	case sortTitleDesc:
		return i18n.T("tui.sort.titleDesc")
	default:
		return i18n.T("tui.sort.dateDesc")
	}
}
