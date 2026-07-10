package tui

import (
	"context"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/carloslimasis/skald/internal/model"
)

// cmdTimeout bounds every repository call issued from the UI so a misbehaving
// backend can never wedge the event loop.
const cmdTimeout = 10 * time.Second

// --- Messages ---------------------------------------------------------------

// entriesLoadedMsg carries the result of an asynchronous List call.
type entriesLoadedMsg struct {
	entries []model.Entry
	err     error
}

// statsLoadedMsg carries the result of an asynchronous Stats call.
type statsLoadedMsg struct {
	stats model.Stats
	err   error
}

// entrySavedMsg is emitted after a successful Create/Update.
type entrySavedMsg struct {
	created bool
	err     error
}

// entryDeletedMsg is emitted after a Delete.
type entryDeletedMsg struct {
	err error
}

// exportReadyMsg carries rendered export markdown (or a failure).
type exportReadyMsg struct {
	markdown string
	err      error
}

// statusMsg sets a transient status-bar message.
type statusMsg struct {
	text  string
	isErr bool
}

// clearStatusMsg wipes the status bar after a delay, but only if it still owns
// the current generation (a newer flash supersedes an older one's timer).
type clearStatusMsg struct{ gen int }

// --- Commands ---------------------------------------------------------------

// loadEntries lists entries newest-first through the repository.
func (a *App) loadEntries() tea.Cmd {
	repo := a.repo
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), cmdTimeout)
		defer cancel()
		f := model.Filter{SortBy: model.SortByDate, SortDesc: true}
		entries, err := repo.List(ctx, f)
		return entriesLoadedMsg{entries: entries, err: err}
	}
}

// loadStats fetches aggregate metrics for the dashboard.
func (a *App) loadStats() tea.Cmd {
	repo := a.repo
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), cmdTimeout)
		defer cancel()
		stats, err := repo.Stats(ctx)
		return statsLoadedMsg{stats: stats, err: err}
	}
}

// saveEntry creates or updates an entry depending on whether it carries an ID.
func (a *App) saveEntry(e model.Entry) tea.Cmd {
	repo := a.repo
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), cmdTimeout)
		defer cancel()
		if e.ID == 0 {
			err := repo.Create(ctx, &e)
			return entrySavedMsg{created: true, err: err}
		}
		err := repo.Update(ctx, &e)
		return entrySavedMsg{created: false, err: err}
	}
}

// deleteEntry removes an entry by ID.
func (a *App) deleteEntry(id int64) tea.Cmd {
	repo := a.repo
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), cmdTimeout)
		defer cancel()
		return entryDeletedMsg{err: repo.Delete(ctx, id)}
	}
}

// buildExport runs the injected exporter over the current entries.
func (a *App) buildExport() tea.Cmd {
	exporter := a.exporter
	entries := a.entries
	return func() tea.Msg {
		if exporter == nil {
			return exportReadyMsg{err: errExportUnavailable}
		}
		md, err := exporter(entries)
		return exportReadyMsg{markdown: md, err: err}
	}
}

// statusDuration is how long a flashed status message stays visible.
const statusDuration = 4 * time.Second

// flashStatus shows a transient status message. The auto-clear timer is armed
// by the statusMsg handler so it can be tagged with the message's generation.
func flashStatus(text string, isErr bool) tea.Cmd {
	return func() tea.Msg { return statusMsg{text: text, isErr: isErr} }
}
