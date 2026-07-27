// Package tui implements skald's Bubble Tea terminal UI. It operates purely
// through an injected model.Repository and an optional Markdown exporter, so it
// carries no dependency on the storage layer.
package tui

import (
	"time"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"

	"github.com/carloslimasis/skald/internal/i18n"
	"github.com/carloslimasis/skald/internal/model"
	"github.com/carloslimasis/skald/internal/tui/styles"
)

// MarkdownExporter renders a set of entries to a Markdown document. It bridges
// the export track; a nil exporter makes the export-preview view show a
// "preview unavailable" notice.
type MarkdownExporter func([]model.Entry) (string, error)

// view enumerates the top-level screens.
type view int

const (
	viewList view = iota
	viewDetail
	viewForm
	viewDashboard
	viewExport
)

// App is skald's root Bubble Tea model. It routes between views and owns the
// shared chrome (header, status bar, help).
type App struct {
	repo     model.Repository
	exporter MarkdownExporter
	theme    *styles.Theme
	keys     keyMap

	help    help.Model
	spinner spinner.Model

	width  int
	height int

	view    view
	loading bool
	entries []model.Entry

	// catFilter is the active category filter (empty/all-false = show all).
	catFilter map[model.Category]bool

	// sortMode indexes the active list ordering (see order.go).
	sortMode int

	list      list.Model
	detail    detailModel
	dashboard dashboardModel
	export    exportModel
	form      *formModel

	// delete confirmation overlay (over the list view).
	confirming   bool
	confirmEntry model.Entry

	// transient status line.
	status      string
	statusIsErr bool
	statusGen   int
}

// New constructs the App wired to a repository and an optional exporter.
func New(repo model.Repository, exporter MarkdownExporter) *App {
	theme := styles.DefaultTheme()

	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = theme.Accent

	h := help.New()
	h.Styles.ShortKey = theme.Key
	h.Styles.FullKey = theme.Key
	h.Styles.ShortDesc = theme.Faint
	h.Styles.FullDesc = theme.Faint

	return &App{
		repo:      repo,
		exporter:  exporter,
		theme:     theme,
		keys:      defaultKeyMap(),
		help:      h,
		spinner:   sp,
		view:      viewList,
		loading:   true,
		list:      newList(theme),
		detail:    newDetail(theme),
		dashboard: newDashboard(theme),
		export:    newExport(theme),
	}
}

// Init kicks off the initial spinner and asynchronous entry load.
func (a *App) Init() tea.Cmd {
	return tea.Batch(a.spinner.Tick, a.loadEntries())
}

// Run sets up the alt-screen program and blocks until the user quits.
func Run(repo model.Repository, exporter MarkdownExporter) error {
	p := tea.NewProgram(New(repo, exporter), tea.WithAltScreen())
	_, err := p.Run()
	return err
}

// chromeHeight is the number of lines consumed by the fixed chrome: the top
// bar, the filter/spacer row, the status line, and the help bar. The help bar
// grows when the full help (?) is toggled, so it is measured dynamically.
func (a *App) chromeHeight() int {
	return 3 + lipgloss.Height(a.helpView())
}

// contentHeight is the height available to a view's body, after chrome.
func (a *App) contentHeight() int {
	h := a.height - a.chromeHeight()
	if h < 1 {
		return 1
	}
	return h
}

func (a *App) contentWidth() int {
	if a.width < 1 {
		return 1
	}
	return a.width
}

// Update is the central event router.
func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
		a.applySizes()
		return a, nil

	case spinner.TickMsg:
		if a.loading {
			var cmd tea.Cmd
			a.spinner, cmd = a.spinner.Update(msg)
			return a, cmd
		}
		return a, nil

	case entriesLoadedMsg:
		return a.onEntriesLoaded(msg)

	case statsLoadedMsg:
		if msg.err != nil {
			return a, flashStatus(i18n.T("tui.status.statsFailed")+msg.err.Error(), true)
		}
		a.dashboard.setStats(msg.stats)
		return a, nil

	case entrySavedMsg:
		return a.onEntrySaved(msg)

	case entryDeletedMsg:
		if msg.err != nil {
			return a, flashStatus(i18n.T("tui.status.deleteFailed")+msg.err.Error(), true)
		}
		a.loading = true
		return a, tea.Batch(a.spinner.Tick, a.loadEntries(), flashStatus(i18n.T("tui.status.deleted"), false))

	case exportReadyMsg:
		a.export.setResult(msg.markdown, msg.err)
		return a, nil

	case statusMsg:
		a.statusGen++
		a.status = msg.text
		a.statusIsErr = msg.isErr
		gen := a.statusGen
		return a, tea.Tick(statusDuration, func(time.Time) tea.Msg {
			return clearStatusMsg{gen: gen}
		})

	case clearStatusMsg:
		if msg.gen == a.statusGen {
			a.status = ""
			a.statusIsErr = false
		}
		return a, nil

	case tea.KeyMsg:
		return a.handleKey(msg)
	}

	// Forward other messages (e.g. filter/blink ticks) to the active view.
	return a.forward(msg)
}

// applySizes propagates the current window size to every sub-view.
func (a *App) applySizes() {
	w, h := a.contentWidth(), a.contentHeight()
	a.list.SetSize(w, h)
	a.detail.setSize(w, h)
	a.dashboard.setSize(w, h)
	a.export.setSize(w, h)
	a.help.Width = w
	if a.form != nil {
		a.form.setSize(w, h)
	}
}

func (a *App) onEntriesLoaded(msg entriesLoadedMsg) (tea.Model, tea.Cmd) {
	a.loading = false
	if msg.err != nil {
		return a, flashStatus(i18n.T("tui.status.loadFailed")+msg.err.Error(), true)
	}
	a.entries = msg.entries
	return a, a.refreshList()
}

func (a *App) onEntrySaved(msg entrySavedMsg) (tea.Model, tea.Cmd) {
	if msg.err != nil {
		// Stay on the form so the user can correct and retry.
		return a, flashStatus(i18n.T("tui.status.saveFailed")+msg.err.Error(), true)
	}
	a.form = nil
	a.view = viewList
	a.loading = true
	status := i18n.T("tui.status.updated")
	if msg.created {
		status = i18n.T("tui.status.created")
	}
	return a, tea.Batch(a.spinner.Tick, a.loadEntries(), flashStatus(status, false))
}

// handleKey routes key presses based on the active view and modal state.
func (a *App) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// ctrl+c always quits, regardless of modal state.
	if msg.String() == "ctrl+c" {
		return a, tea.Quit
	}

	// Delete confirmation modal takes precedence.
	if a.confirming {
		switch {
		case key.Matches(msg, a.keys.Confirm):
			id := a.confirmEntry.ID
			a.confirming = false
			return a, a.deleteEntry(id)
		case key.Matches(msg, a.keys.Cancel):
			a.confirming = false
			return a, nil
		}
		return a, nil
	}

	switch a.view {
	case viewList:
		return a.handleListKey(msg)
	case viewForm:
		return a.handleFormKey(msg)
	default:
		return a.handleOverlayKey(msg)
	}
}

func (a *App) handleListKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// While typing in the filter, let the list consume everything except esc.
	if a.list.SettingFilter() {
		return a.forward(msg)
	}

	switch {
	case key.Matches(msg, a.keys.Quit):
		return a, tea.Quit

	case key.Matches(msg, a.keys.Help):
		a.help.ShowAll = !a.help.ShowAll
		a.applySizes()
		return a, nil

	case key.Matches(msg, a.keys.Open):
		if e, ok := selectedEntry(a.list); ok {
			a.detail.setEntry(e)
			a.view = viewDetail
		}
		return a, nil

	case key.Matches(msg, a.keys.Add):
		a.form = newForm(a.theme, nil)
		a.form.setSize(a.contentWidth(), a.contentHeight())
		a.view = viewForm
		return a, a.form.init()

	case key.Matches(msg, a.keys.Edit):
		if e, ok := selectedEntry(a.list); ok {
			a.form = newForm(a.theme, &e)
			a.form.setSize(a.contentWidth(), a.contentHeight())
			a.view = viewForm
			return a, a.form.init()
		}
		return a, nil

	case key.Matches(msg, a.keys.Delete):
		if e, ok := selectedEntry(a.list); ok {
			a.confirming = true
			a.confirmEntry = e
		}
		return a, nil

	case key.Matches(msg, a.keys.Dashboard):
		a.view = viewDashboard
		return a, a.loadStats()

	case key.Matches(msg, a.keys.Export):
		a.view = viewExport
		a.export.setResult("", nil) // reset to "generating…"
		return a, a.buildExport()

	case key.Matches(msg, a.keys.Refresh):
		a.loading = true
		return a, tea.Batch(a.spinner.Tick, a.loadEntries())

	case key.Matches(msg, a.keys.FilterCat):
		return a, a.toggleCategory(int(msg.String()[0] - '0'))

	case key.Matches(msg, a.keys.FilterClear):
		return a, a.clearCategoryFilter()

	case key.Matches(msg, a.keys.Sort):
		return a, a.cycleSort()
	}

	return a.forward(msg)
}

func (a *App) handleFormKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// Esc abandons the form.
	if msg.String() == "esc" {
		a.form = nil
		a.view = viewList
		return a, nil
	}
	if a.form == nil {
		a.view = viewList
		return a, nil
	}
	cmd := a.form.update(msg)
	if a.form.state() == huh.StateCompleted {
		return a, a.saveEntry(a.form.entry())
	}
	if a.form.state() == huh.StateAborted {
		a.form = nil
		a.view = viewList
		return a, nil
	}
	return a, cmd
}

func (a *App) handleOverlayKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, a.keys.Quit):
		return a, tea.Quit
	case key.Matches(msg, a.keys.Back):
		a.view = viewList
		return a, nil
	case a.view == viewExport && key.Matches(msg, a.keys.Save):
		return a, a.saveExport()
	}
	return a.forward(msg)
}

// forward passes a message to the currently active view's own Update.
func (a *App) forward(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch a.view {
	case viewList:
		a.list, cmd = a.list.Update(msg)
	case viewDetail:
		a.detail, cmd = a.detail.update(msg)
	case viewExport:
		a.export, cmd = a.export.update(msg)
	case viewForm:
		if a.form != nil {
			cmd = a.form.update(msg)
		}
	}
	return a, cmd
}

// clamp constrains v to [lo, hi].
func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

var _ tea.Model = (*App)(nil)
