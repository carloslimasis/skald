// Package export turns a slice of achievement entries into a formatted
// Markdown brag document, with customizable templates and a terminal preview.
//
// The rendering pipeline is:
//
//	entries -> group by period -> group by category -> text/template -> Markdown
//
// The default template is embedded in the binary (see templates/), but callers
// may override it with their own file via Options.TemplatePath. Preview renders
// the resulting Markdown to ANSI using glamour for display in a terminal.
package export

import (
	"bytes"
	"embed"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"text/template"
	"time"

	"github.com/charmbracelet/glamour"

	"github.com/carloslimasis/skald/internal/model"
)

//go:embed templates/default.md.tmpl
var embeddedTemplates embed.FS

// timeNow is the clock used for the "generated at" footer. It is a variable so
// tests can make output deterministic; production always uses time.Now.
var timeNow = time.Now

// GroupMode selects the primary period grouping for the document.
type GroupMode string

const (
	// GroupByMonth groups entries by calendar month.
	GroupByMonth GroupMode = "month"
	// GroupByQuarter groups entries by calendar quarter (the default).
	GroupByQuarter GroupMode = "quarter"
	// GroupByYear groups entries by calendar year.
	GroupByYear GroupMode = "year"
	// GroupByNone keeps all entries in a single ungrouped section.
	GroupByNone GroupMode = "none"
)

// Valid reports whether g is a known grouping mode.
func (g GroupMode) Valid() bool {
	switch g {
	case GroupByMonth, GroupByQuarter, GroupByYear, GroupByNone:
		return true
	default:
		return false
	}
}

// Options configures a Markdown render.
type Options struct {
	// Title is the document's H1 heading.
	Title string
	// GroupBy is the primary period grouping (default: GroupByQuarter).
	GroupBy GroupMode
	// TemplatePath optionally points at a user template file that overrides
	// the embedded default. When empty, the embedded default is used.
	TemplatePath string
}

// DefaultOptions returns the baseline options: a sensible title, quarterly
// grouping, and the embedded default template.
func DefaultOptions() Options {
	return Options{
		Title:   "Documento de Conquistas",
		GroupBy: GroupByQuarter,
	}
}

// RenderMarkdown renders entries to a Markdown string using opts.
func RenderMarkdown(entries []model.Entry, opts Options) (string, error) {
	var buf bytes.Buffer
	if err := Render(&buf, entries, opts); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// Render writes the Markdown brag document for entries to w.
//
// Entries are grouped by period (per opts.GroupBy) and then by category in
// model.AllCategories() order, each category's entries sorted by date
// descending. Empty input still produces a valid document with a note.
func Render(w io.Writer, entries []model.Entry, opts Options) error {
	if opts.GroupBy == "" {
		opts.GroupBy = GroupByQuarter
	}
	if !opts.GroupBy.Valid() {
		return fmt.Errorf("export: invalid group mode %q", opts.GroupBy)
	}
	if strings.TrimSpace(opts.Title) == "" {
		opts.Title = DefaultOptions().Title
	}

	tmpl, err := loadTemplate(opts.TemplatePath)
	if err != nil {
		return err
	}

	data := buildDocument(entries, opts)
	return tmpl.Execute(w, data)
}

// Preview renders a Markdown document to ANSI styled for a terminal of the
// given width, using glamour's automatic (light/dark) style.
func Preview(markdown string, width int) (string, error) {
	if width <= 0 {
		width = 80
	}
	r, err := glamour.NewTermRenderer(
		glamour.WithAutoStyle(),
		glamour.WithWordWrap(width),
	)
	if err != nil {
		return "", fmt.Errorf("export: build previewer: %w", err)
	}
	out, err := r.Render(markdown)
	if err != nil {
		return "", fmt.Errorf("export: render preview: %w", err)
	}
	return out, nil
}

// --- template data model ------------------------------------------------

// document is the root value handed to the template.
type document struct {
	Title       string
	GroupBy     GroupMode
	Grouped     bool // false when GroupBy == GroupByNone
	GeneratedAt time.Time
	Total       int
	Groups      []group
}

// group is one period bucket (e.g. a quarter) holding categorized entries.
type group struct {
	Label      string
	Count      int
	Categories []categoryGroup
}

// categoryGroup holds the entries of one category within a period.
type categoryGroup struct {
	Category model.Category
	Label    string
	Entries  []model.Entry
}

// buildDocument transforms and groups entries into the template's data model.
func buildDocument(entries []model.Entry, opts Options) document {
	doc := document{
		Title:       opts.Title,
		GroupBy:     opts.GroupBy,
		Grouped:     opts.GroupBy != GroupByNone,
		GeneratedAt: timeNow(),
		Total:       len(entries),
	}

	// Bucket entries by period key, preserving a stable sort key and label.
	type bucket struct {
		sortKey int
		label   string
		entries []model.Entry
	}
	buckets := make(map[int]*bucket)
	var order []int
	for _, e := range entries {
		key, label := periodKey(e.OccurredAt, opts.GroupBy)
		b, ok := buckets[key]
		if !ok {
			b = &bucket{sortKey: key, label: label}
			buckets[key] = b
			order = append(order, key)
		}
		b.entries = append(b.entries, e)
	}

	// Most recent period first.
	sort.Slice(order, func(i, j int) bool { return order[i] > order[j] })

	for _, key := range order {
		b := buckets[key]
		g := group{Label: b.label, Count: len(b.entries)}
		g.Categories = groupByCategory(b.entries)
		doc.Groups = append(doc.Groups, g)
	}
	return doc
}

// groupByCategory splits entries into per-category buckets following
// model.AllCategories() order; within each, entries are sorted by date desc.
func groupByCategory(entries []model.Entry) []categoryGroup {
	byCat := make(map[model.Category][]model.Entry)
	for _, e := range entries {
		byCat[e.Category] = append(byCat[e.Category], e)
	}

	var out []categoryGroup
	seen := make(map[model.Category]bool)
	appendCat := func(c model.Category) {
		es := byCat[c]
		if len(es) == 0 {
			return
		}
		seen[c] = true
		sort.SliceStable(es, func(i, j int) bool {
			return es[i].OccurredAt.After(es[j].OccurredAt)
		})
		out = append(out, categoryGroup{Category: c, Label: c.Label(), Entries: es})
	}

	for _, c := range model.AllCategories() {
		appendCat(c)
	}
	// Include any unknown/custom categories after the known ones, sorted for
	// determinism, so no entry is silently dropped.
	var extras []model.Category
	for c := range byCat {
		if !seen[c] {
			extras = append(extras, c)
		}
	}
	sort.Slice(extras, func(i, j int) bool { return extras[i] < extras[j] })
	for _, c := range extras {
		appendCat(c)
	}
	return out
}

// periodKey returns a descending-sortable integer key and a human label for
// the period that t falls into under mode.
func periodKey(t time.Time, mode GroupMode) (int, string) {
	y := t.Year()
	switch mode {
	case GroupByMonth:
		return y*100 + int(t.Month()), monthLabel(t)
	case GroupByYear:
		return y, yearLabel(t)
	case GroupByNone:
		return 0, ""
	default: // GroupByQuarter
		q := quarterOf(t)
		return y*10 + q, quarterLabel(t)
	}
}

func quarterOf(t time.Time) int {
	return (int(t.Month())-1)/3 + 1
}

// ptMonths holds pt-BR month names indexed 1..12.
var ptMonths = [...]string{
	"", "Janeiro", "Fevereiro", "Março", "Abril", "Maio", "Junho",
	"Julho", "Agosto", "Setembro", "Outubro", "Novembro", "Dezembro",
}

func monthLabel(t time.Time) string {
	return fmt.Sprintf("%s de %d", ptMonths[int(t.Month())], t.Year())
}

func quarterLabel(t time.Time) string {
	return fmt.Sprintf("%dº Trimestre de %d", quarterOf(t), t.Year())
}

func yearLabel(t time.Time) string {
	return fmt.Sprintf("%d", t.Year())
}

// formatDate renders a date as ISO (YYYY-MM-DD) for stable, locale-free output.
func formatDate(t time.Time) string {
	return t.Format("2006-01-02")
}

// funcMap exposes helpers to templates.
func funcMap() template.FuncMap {
	return template.FuncMap{
		"formatDate":    formatDate,
		"monthLabel":    monthLabel,
		"quarterLabel":  quarterLabel,
		"yearLabel":     yearLabel,
		"categoryLabel": func(c model.Category) string { return c.Label() },
		"join":          strings.Join,
	}
}

// loadTemplate returns the parsed template: the user's file at path, or the
// embedded default when path is empty.
func loadTemplate(path string) (*template.Template, error) {
	if strings.TrimSpace(path) != "" {
		raw, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("export: read template %q: %w", path, err)
		}
		tmpl, err := template.New("brag").Funcs(funcMap()).Parse(string(raw))
		if err != nil {
			return nil, fmt.Errorf("export: parse template %q: %w", path, err)
		}
		return tmpl, nil
	}

	raw, err := embeddedTemplates.ReadFile("templates/default.md.tmpl")
	if err != nil {
		return nil, fmt.Errorf("export: read embedded template: %w", err)
	}
	tmpl, err := template.New("brag").Funcs(funcMap()).Parse(string(raw))
	if err != nil {
		return nil, fmt.Errorf("export: parse embedded template: %w", err)
	}
	return tmpl, nil
}
