package tui

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/carloslimasis/skald/internal/i18n"
	"github.com/carloslimasis/skald/internal/tui/styles"
)

// errExportUnavailable is surfaced when no exporter was injected.
var errExportUnavailable = errors.New("exporter unavailable")

// exportModel previews the generated Markdown export inside a viewport,
// rendered through glamour.
type exportModel struct {
	theme    *styles.Theme
	viewport viewport.Model
	markdown string
	err      error
	ready    bool
	width    int
	height   int
}

func newExport(theme *styles.Theme) exportModel {
	return exportModel{theme: theme}
}

func (x *exportModel) setSize(w, h int) {
	x.width, x.height = w, h
	if !x.ready {
		x.viewport = viewport.New(w, h)
		x.ready = true
	} else {
		x.viewport.Width = w
		x.viewport.Height = h
	}
	x.render()
}

func (x *exportModel) setResult(md string, err error) {
	x.markdown = md
	x.err = err
	x.render()
	if x.ready {
		x.viewport.GotoTop()
	}
}

func (x *exportModel) render() {
	if !x.ready {
		return
	}
	x.viewport.SetContent(x.content())
}

func (x exportModel) content() string {
	t := x.theme
	switch {
	case errors.Is(x.err, errExportUnavailable):
		return t.Faint.Render(i18n.T("tui.export.unavailable") + "\n\n" + i18n.T("tui.export.unavailableHint"))
	case x.err != nil:
		return t.StatusErr.Render(i18n.T("tui.export.failed")) + t.Value.Render(x.err.Error())
	case x.markdown == "":
		return t.Faint.Render(i18n.T("tui.export.generating"))
	default:
		return renderMarkdown(x.markdown, x.width)
	}
}

func (x exportModel) view() string {
	if !x.ready {
		return ""
	}
	return x.viewport.View()
}

func (x exportModel) update(msg tea.Msg) (exportModel, tea.Cmd) {
	var cmd tea.Cmd
	x.viewport, cmd = x.viewport.Update(msg)
	return x, cmd
}

// exportSavePath resolves the default save location for the export preview:
// ~/skald-export-<date>.md, falling back to the working directory when the
// home directory can't be resolved.
func exportSavePath(now time.Time) string {
	name := fmt.Sprintf("skald-export-%s.md", now.Format("2006-01-02"))
	home, err := os.UserHomeDir()
	if err != nil {
		return name
	}
	return filepath.Join(home, name)
}

// saveExport writes the previewed Markdown to the default path and reports the
// outcome on the status line.
func (a *App) saveExport() tea.Cmd {
	if a.export.err != nil || a.export.markdown == "" {
		return flashStatus(i18n.T("tui.export.nothingToSave"), true)
	}
	md := a.export.markdown
	return func() tea.Msg {
		path := exportSavePath(time.Now())
		if err := os.WriteFile(path, []byte(md), 0o644); err != nil {
			return statusMsg{text: i18n.T("tui.export.saveFailed") + err.Error(), isErr: true}
		}
		return statusMsg{text: i18n.T("tui.export.saved", map[string]any{"Path": path}), isErr: false}
	}
}
