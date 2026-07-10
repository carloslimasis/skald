package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/lipgloss"

	"github.com/carloslimasis/skald/internal/model"
	"github.com/carloslimasis/skald/internal/tui/styles"
)

// detailModel renders a single entry: a metadata header plus the Markdown
// description rendered through glamour inside a scrollable viewport.
type detailModel struct {
	theme    *styles.Theme
	viewport viewport.Model
	entry    model.Entry
	ready    bool
	width    int
	height   int
}

func newDetail(theme *styles.Theme) detailModel {
	return detailModel{theme: theme}
}

// setEntry loads an entry and re-renders the viewport content.
func (d *detailModel) setEntry(e model.Entry) {
	d.entry = e
	d.render()
	d.viewport.GotoTop()
}

func (d *detailModel) setSize(w, h int) {
	d.width, d.height = w, h
	if !d.ready {
		d.viewport = viewport.New(w, h)
		d.ready = true
	} else {
		d.viewport.Width = w
		d.viewport.Height = h
	}
	d.render()
}

func (d *detailModel) render() {
	if !d.ready || d.width == 0 {
		return
	}
	d.viewport.SetContent(d.body())
}

// header is the metadata block drawn above the scrolling body.
func (d detailModel) header() string {
	t := d.theme
	title := t.Title.Render(d.entry.Title)
	badge := t.CategoryBadge(d.entry.Category)

	rows := []string{lipgloss.JoinHorizontal(lipgloss.Left, title, "  ", badge), ""}

	meta := func(label, val string) string {
		if strings.TrimSpace(val) == "" {
			return ""
		}
		return t.Key.Render(label+": ") + t.Value.Render(val)
	}

	if line := meta("Data", d.entry.OccurredAt.Format("02 Jan 2006")); line != "" {
		rows = append(rows, line)
	}
	if line := meta("Projeto", d.entry.Project); line != "" {
		rows = append(rows, line)
	}
	if line := meta("Impacto", d.entry.Impact); line != "" {
		rows = append(rows, line)
	}
	if names := d.entry.TagNames(); len(names) > 0 {
		chips := make([]string, len(names))
		for i, n := range names {
			chips[i] = t.TagChip(n)
		}
		rows = append(rows, t.Key.Render("Tags: ")+strings.Join(chips, " "))
	}
	if len(d.entry.Links) > 0 {
		rows = append(rows, t.Key.Render("Links:"))
		for _, l := range d.entry.Links {
			label := l.Label
			if label == "" {
				label = l.URL
			}
			rows = append(rows, "  "+t.Accent.Render("→ ")+t.Value.Render(label)+" "+t.Faint.Render(l.URL))
		}
	}
	return strings.Join(rows, "\n")
}

// body composes the header, a rule, and the glamour-rendered description.
func (d detailModel) body() string {
	desc := strings.TrimSpace(d.entry.Description)
	if desc == "" {
		desc = "*Sem descrição.*"
	}
	rendered := renderMarkdown(desc, d.width)
	rule := d.theme.Faint.Render(strings.Repeat("─", max(1, d.width)))
	return d.header() + "\n" + rule + "\n" + rendered
}

func (d detailModel) view() string {
	if !d.ready {
		return ""
	}
	scroll := ""
	if d.viewport.TotalLineCount() > d.viewport.Height {
		scroll = d.theme.Faint.Render(fmt.Sprintf("  %3.0f%%", d.viewport.ScrollPercent()*100))
	}
	return d.viewport.View() + scroll
}

func (d detailModel) update(msg tea.Msg) (detailModel, tea.Cmd) {
	var cmd tea.Cmd
	d.viewport, cmd = d.viewport.Update(msg)
	return d, cmd
}

// renderMarkdown renders Markdown to ANSI using glamour's dark style, wrapped
// to the available width. Failures degrade to the raw source.
func renderMarkdown(src string, width int) string {
	if width <= 0 {
		width = 80
	}
	r, err := glamour.NewTermRenderer(
		glamour.WithStandardStyle("dark"),
		glamour.WithWordWrap(width),
	)
	if err != nil {
		return src
	}
	out, err := r.Render(src)
	if err != nil {
		return src
	}
	return out
}
