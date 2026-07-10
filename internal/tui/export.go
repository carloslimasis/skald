package tui

import (
	"errors"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/carloslimasis/skald/internal/tui/styles"
)

// errExportUnavailable is surfaced when no exporter was injected.
var errExportUnavailable = errors.New("exportador indisponível")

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
		return t.Faint.Render(
			"Pré-visualização indisponível.\n\n" +
				"Nenhum exportador foi conectado a esta sessão. " +
				"A exportação em Markdown fica disponível quando o app é iniciado pela CLI.")
	case x.err != nil:
		return t.StatusErr.Render("Falha ao gerar exportação: ") + t.Value.Render(x.err.Error())
	case x.markdown == "":
		return t.Faint.Render("Gerando pré-visualização…")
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
