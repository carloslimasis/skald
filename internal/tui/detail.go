package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/glamour/ansi"
	glamourstyles "github.com/charmbracelet/glamour/styles"
	"github.com/charmbracelet/lipgloss"

	"github.com/carloslimasis/skald/internal/i18n"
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

	if line := meta(i18n.T("tui.detail.date"), fmtDate(d.entry.OccurredAt)); line != "" {
		rows = append(rows, line)
	}
	if line := meta(i18n.T("tui.detail.project"), d.entry.Project); line != "" {
		rows = append(rows, line)
	}
	if line := meta(i18n.T("tui.detail.impact"), d.entry.Impact); line != "" {
		rows = append(rows, line)
	}
	if names := d.entry.TagNames(); len(names) > 0 {
		chips := make([]string, len(names))
		for i, n := range names {
			chips[i] = t.TagChip(n)
		}
		rows = append(rows, t.Key.Render(i18n.T("tui.detail.tags")+": ")+strings.Join(chips, " "))
	}
	if len(d.entry.Links) > 0 {
		rows = append(rows, t.Key.Render(i18n.T("tui.detail.links")+":"))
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
		desc = i18n.T("tui.detail.noDescription")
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

// renderMarkdown renders Markdown to ANSI using skald's monochrome glamour
// style, wrapped to the available width. Failures degrade to the raw source.
func renderMarkdown(src string, width int) string {
	if width <= 0 {
		width = 80
	}
	r, err := glamour.NewTermRenderer(
		glamour.WithStyles(monoGlamourStyle),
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

func strPtr(s string) *string { return &s }
func boolPtr(b bool) *bool    { return &b }

// monoGlamourStyle is a monochrome (violet) glamour style derived from the dark
// preset: headings and inline emphasis become tones of the theme hue, and code
// syntax highlighting is disabled so rendered Markdown stays on-palette.
var monoGlamourStyle = func() ansi.StyleConfig {
	c := glamourstyles.DarkStyleConfig

	c.H1.Color = strPtr("#EDE9FE")
	c.H1.BackgroundColor = strPtr("#6D28D9")
	c.H1.Bold = boolPtr(true)
	c.H2.Color = strPtr("#C4B5FD")
	c.H3.Color = strPtr("#B29CF9")
	c.H4.Color = strPtr("#9E95C0")
	c.H5.Color = strPtr("#9E95C0")
	c.H6.Color = strPtr("#6E6790")

	c.Strong.Color = strPtr("#C4B5FD")
	c.Emph.Color = strPtr("#9E95C0")
	c.Link.Color = strPtr("#B29CF9")
	c.LinkText.Color = strPtr("#B29CF9")
	c.BlockQuote.Color = strPtr("#9E95C0")

	c.Code.Color = strPtr("#C4B5FD")
	c.Code.BackgroundColor = strPtr("#1E1B2E")
	// Disable coloured syntax highlighting so code blocks stay monochrome.
	c.CodeBlock.Chroma = nil

	return c
}()
