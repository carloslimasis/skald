package tui

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/lipgloss"

	"github.com/carloslimasis/skald/internal/model"
	"github.com/carloslimasis/skald/internal/tui/styles"
)

// entryItem adapts a model.Entry to the bubbles/list Item interface.
type entryItem struct {
	entry model.Entry
	theme *styles.Theme
}

func (i entryItem) Title() string {
	dot := lipgloss.NewStyle().
		Foreground(i.theme.CategoryColor(i.entry.Category)).
		Render("●")
	return dot + " " + i.entry.Title
}

func (i entryItem) Description() string {
	// Segments: date · category · tags.
	date := fmtDate(i.entry.OccurredAt)
	seg := []string{
		i.theme.Faint.Render(date),
		lipgloss.NewStyle().
			Foreground(i.theme.CategoryColor(i.entry.Category)).
			Render(i.entry.Category.Label()),
	}
	if names := i.entry.TagNames(); len(names) > 0 {
		chips := make([]string, 0, len(names))
		for _, n := range names {
			chips = append(chips, i.theme.TagChip(n))
		}
		seg = append(seg, strings.Join(chips, " "))
	}
	return strings.Join(seg, i.theme.Faint.Render(" · "))
}

// FilterValue powers the list's built-in fuzzy filter.
func (i entryItem) FilterValue() string {
	return i.entry.Title + " " + i.entry.Project + " " + strings.Join(i.entry.TagNames(), " ")
}

// newList builds a configured list.Model for the entries view.
func newList(theme *styles.Theme) list.Model {
	delegate := list.NewDefaultDelegate()

	ds := delegate.Styles
	ds.SelectedTitle = ds.SelectedTitle.
		Foreground(theme.Palette.Primary).
		BorderForeground(theme.Palette.Primary).
		Bold(true)
	ds.SelectedDesc = ds.SelectedDesc.
		Foreground(theme.Palette.Muted).
		BorderForeground(theme.Palette.Primary)
	ds.NormalTitle = ds.NormalTitle.Foreground(theme.Palette.Text)
	ds.NormalDesc = ds.NormalDesc.Foreground(theme.Palette.Subtle)
	ds.DimmedTitle = ds.DimmedTitle.Foreground(theme.Palette.Subtle)
	delegate.Styles = ds

	l := list.New(nil, delegate, 0, 0)
	l.Title = "Minhas conquistas"
	l.SetShowHelp(false) // app renders its own help bar
	l.SetShowStatusBar(true)
	l.SetFilteringEnabled(true)
	l.SetStatusBarItemName("conquista", "conquistas")
	l.SetShowPagination(true)
	l.Styles.Title = theme.Header
	l.Styles.StatusBar = theme.Faint
	l.Styles.NoItems = theme.Faint.Padding(1, 2)
	l.FilterInput.Prompt = "Filtrar: "
	l.FilterInput.PromptStyle = theme.Key
	l.FilterInput.Cursor.Style = theme.Accent

	// Localize the built-in filter/help strings surfaced by bubbles.
	l.FilterInput.Placeholder = "título, projeto ou tag"
	return l
}

// filteredCountRe matches bubbles' "<n> filtered" status fragment.
var filteredCountRe = regexp.MustCompile(`(\d+) filtered`)

// localizeListView rewrites bubbles' built-in English filter/empty strings into
// grammatical pt-BR. bubbles v1 hardcodes these with no setter, so we patch the
// already-rendered output.
func localizeListView(s string) string {
	s = strings.ReplaceAll(s, "Nothing matched", "Nada encontrado")
	s = strings.ReplaceAll(s, "No conquistas.", "Nenhuma conquista encontrada.")
	s = strings.ReplaceAll(s, "No conquistas", "Nenhuma conquista")
	s = filteredCountRe.ReplaceAllStringFunc(s, func(m string) string {
		n := strings.TrimSuffix(m, " filtered")
		if n == "1" {
			return "1 oculta"
		}
		return n + " ocultas"
	})
	return s
}

// toItems wraps entries as list items bound to the theme.
func toItems(entries []model.Entry, theme *styles.Theme) []list.Item {
	items := make([]list.Item, len(entries))
	for i, e := range entries {
		items[i] = entryItem{entry: e, theme: theme}
	}
	return items
}

// selectedEntry returns the entry under the cursor, if any.
func selectedEntry(l list.Model) (model.Entry, bool) {
	it, ok := l.SelectedItem().(entryItem)
	if !ok {
		return model.Entry{}, false
	}
	return it.entry, true
}

// listCountLabel is a small helper for the status line.
func listCountLabel(n int) string {
	if n == 1 {
		return fmt.Sprintf("%d conquista", n)
	}
	return fmt.Sprintf("%d conquistas", n)
}
