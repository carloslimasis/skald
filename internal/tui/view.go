package tui

import (
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/lipgloss"

	"github.com/carloslimasis/skald/internal/i18n"
)

// View renders the full frame: top bar, body, status line, help bar. It also
// overlays the delete-confirmation modal when active.
func (a *App) View() string {
	if a.width == 0 || a.height == 0 {
		return i18n.T("tui.loading")
	}

	// Keep every sub-view sized for the current view and help height (the full
	// help bar grows/shrinks), so the frame never exceeds the terminal.
	a.applySizes()

	body := a.bodyView()
	if a.confirming {
		body = a.overlayConfirm(body)
	}

	frame := lipgloss.JoinVertical(
		lipgloss.Left,
		a.topBar(),
		a.filterBar(),
		body,
		a.statusLine(),
		a.helpView(),
	)
	return frame
}

// topBar renders the brand + breadcrumb strip.
func (a *App) topBar() string {
	t := a.theme
	// Every segment carries the surface background so the whole strip renders as
	// a solid header band without background bleed between styled runs.
	bar := lipgloss.NewStyle().Background(t.Palette.Surface)
	brand := t.Header.Render("✦ skald")
	crumb := bar.Foreground(t.Palette.Secondary).Bold(true).Render(a.viewName())

	left := brand + bar.Foreground(t.Palette.Subtle).Render("  ›  ") + crumb
	gap := a.width - lipgloss.Width(left)
	if gap < 1 {
		return left
	}
	right := bar.Foreground(t.Palette.Muted).Render(a.countLabel())
	if a.view == viewList && len(a.entries) > 0 {
		right = bar.Foreground(t.Palette.Secondary).Render(a.sortLabel()) +
			bar.Foreground(t.Palette.Subtle).Render("  ·  ") +
			bar.Foreground(t.Palette.Muted).Render(a.countLabel())
	}
	if lipgloss.Width(right)+1 > gap {
		right = ""
	}
	spacer := bar.Render(strings.Repeat(" ", a.width-lipgloss.Width(left)-lipgloss.Width(right)))
	return left + spacer + right
}

func (a *App) viewName() string {
	switch a.view {
	case viewDetail:
		return i18n.T("tui.view.detail")
	case viewForm:
		if a.form != nil && a.form.editing {
			return i18n.T("tui.view.edit")
		}
		return i18n.T("tui.view.add")
	case viewDashboard:
		return i18n.T("tui.view.dashboard")
	case viewExport:
		return i18n.T("tui.view.export")
	default:
		return i18n.T("tui.view.entries")
	}
}

// bodyView renders the active view's content, sized to the content area.
func (a *App) bodyView() string {
	h := a.contentHeight()
	w := a.contentWidth()

	if a.loading && a.view == viewList {
		return a.centered(a.spinner.View()+i18n.T("tui.loadingEntries"), w, h)
	}

	var content string
	switch a.view {
	case viewList:
		switch {
		case len(a.entries) == 0:
			content = a.emptyState(w, h)
		case len(a.visibleEntries()) == 0:
			content = a.noMatchState(w, h)
		default:
			content = localizeListView(a.list.View())
		}
	case viewDetail:
		content = a.detail.view()
	case viewForm:
		if a.form != nil {
			content = a.form.view()
		}
	case viewDashboard:
		content = a.dashboard.view()
	case viewExport:
		content = a.export.view()
	}

	// Constrain the block to the content area so the help/status bars stay put.
	return lipgloss.NewStyle().Width(w).Height(h).MaxHeight(h).Render(content)
}

// centered places text in the middle of a w×h area.
func (a *App) centered(s string, w, h int) string {
	return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, s)
}

// emptyState renders a welcoming placeholder when there are no entries yet.
func (a *App) emptyState(w, h int) string {
	t := a.theme
	block := lipgloss.JoinVertical(
		lipgloss.Center,
		t.Accent.Render("✦"),
		"",
		t.Header.Render(i18n.T("tui.empty.title")),
		"",
		t.Faint.Render(i18n.T("tui.empty.hint")),
		"",
		t.Key.Render("a")+t.Faint.Render(i18n.T("tui.empty.add"))+
			t.Faint.Render("   ·   ")+
			t.Key.Render("q")+t.Faint.Render(i18n.T("tui.empty.quit")),
	)
	return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, block)
}

// statusLine renders the transient status message (or a blank line).
func (a *App) statusLine() string {
	if a.status == "" {
		return " "
	}
	st := a.theme.StatusInfo
	if a.statusIsErr {
		st = a.theme.StatusErr
	}
	return a.theme.StatusBar.Render(st.Render(a.status))
}

// helpView renders the context-appropriate help bar.
func (a *App) helpView() string {
	switch a.view {
	case viewForm:
		// huh renders its own field help; show only how to leave.
		return a.theme.Help.Render(i18n.T("tui.help.formBar"))
	case viewList:
		if a.list.SettingFilter() {
			return a.theme.Help.Render(i18n.T("tui.help.filterBar"))
		}
		if len(a.entries) == 0 {
			return a.theme.Help.Render(i18n.T("tui.help.emptyBar"))
		}
		return a.help.View(listHelp{a.keys})
	case viewExport:
		return a.help.View(exportHelpKeys{a.keys})
	default:
		return a.help.View(overlayHelp{a.keys})
	}
}

// overlayConfirm draws a centered delete-confirmation modal over the body.
func (a *App) overlayConfirm(body string) string {
	t := a.theme
	title := t.StatusErr.Render(i18n.T("tui.confirm.delete"))
	name := t.Value.Render(truncate(a.confirmEntry.Title, a.width-12))
	hint := t.Faint.Render(i18n.T("tui.confirm.hint"))
	box := t.Confirm.Render(title + "\n\n" + name + "\n\n" + hint)
	return lipgloss.Place(a.contentWidth(), a.contentHeight(),
		lipgloss.Center, lipgloss.Center, box,
		lipgloss.WithWhitespaceChars(" "))
}

// listHelp / overlayHelp adapt keyMap to the bubbles/help KeyMap interface.
type listHelp struct{ k keyMap }

func (h listHelp) ShortHelp() []key.Binding  { return h.k.listShortHelp() }
func (h listHelp) FullHelp() [][]key.Binding { return h.k.listFullHelp() }

type overlayHelp struct{ k keyMap }

func (h overlayHelp) ShortHelp() []key.Binding  { return h.k.detailHelp() }
func (h overlayHelp) FullHelp() [][]key.Binding { return [][]key.Binding{h.k.detailHelp()} }

type exportHelpKeys struct{ k keyMap }

func (h exportHelpKeys) ShortHelp() []key.Binding  { return h.k.exportHelp() }
func (h exportHelpKeys) FullHelp() [][]key.Binding { return [][]key.Binding{h.k.exportHelp()} }

func truncate(s string, w int) string {
	if w < 1 {
		w = 1
	}
	if lipgloss.Width(s) <= w {
		return s
	}
	if w <= 1 {
		return "…"
	}
	return string([]rune(s)[:w-1]) + "…"
}
