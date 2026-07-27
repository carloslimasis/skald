package tui

import (
	"errors"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"

	"github.com/carloslimasis/skald/internal/i18n"
	"github.com/carloslimasis/skald/internal/model"
	"github.com/carloslimasis/skald/internal/tui/styles"
)

const dateLayout = "2006-01-02"

// formModel wraps a huh.Form for creating or editing an entry. Field values
// are bound to these string fields and assembled back into a model.Entry once
// the form completes.
type formModel struct {
	theme *styles.Theme
	form  *huh.Form

	id        int64
	editing   bool
	createdAt time.Time

	title       string
	description string
	date        string
	category    model.Category
	impact      string
	project     string
	tags        string
	links       string
}

// newForm builds a form. When e is non-nil the form is pre-filled for editing.
func newForm(theme *styles.Theme, e *model.Entry) *formModel {
	f := &formModel{
		theme:    theme,
		date:     time.Now().Format(dateLayout),
		category: model.CategoryDelivery,
	}

	if e != nil {
		f.id = e.ID
		f.editing = e.ID != 0
		f.createdAt = e.CreatedAt
		f.title = e.Title
		f.description = e.Description
		if !e.OccurredAt.IsZero() {
			f.date = e.OccurredAt.Format(dateLayout)
		}
		if e.Category.Valid() {
			f.category = e.Category
		}
		f.impact = e.Impact
		f.project = e.Project
		f.tags = strings.Join(e.TagNames(), ", ")
		f.links = linksToText(e.Links)
	}

	catOpts := make([]huh.Option[model.Category], 0, len(model.AllCategories()))
	for _, c := range model.AllCategories() {
		catOpts = append(catOpts, huh.NewOption(c.Label(), c))
	}

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Key("title").
				Title(i18n.T("form.title")).
				Placeholder(i18n.T("form.titlePlaceholder")).
				Value(&f.title).
				Validate(func(s string) error {
					if strings.TrimSpace(s) == "" {
						return errors.New(i18n.T("form.titleRequired"))
					}
					return nil
				}),
			huh.NewSelect[model.Category]().
				Key("category").
				Title(i18n.T("form.category")).
				Options(catOpts...).
				Value(&f.category),
			huh.NewInput().
				Key("date").
				Title(i18n.T("form.dateField")).
				Value(&f.date).
				Validate(func(s string) error {
					if _, err := time.Parse(dateLayout, strings.TrimSpace(s)); err != nil {
						return errors.New(i18n.T("form.dateInvalid"))
					}
					return nil
				}),
		),
		huh.NewGroup(
			huh.NewText().
				Key("description").
				Title(i18n.T("form.descriptionField")).
				Placeholder(i18n.T("form.descriptionPlaceholder")).
				Lines(6).
				Value(&f.description),
			huh.NewInput().
				Key("impact").
				Title(i18n.T("form.impact")).
				Placeholder(i18n.T("form.impactPlaceholder")).
				Value(&f.impact),
			huh.NewInput().
				Key("project").
				Title(i18n.T("form.project")).
				Value(&f.project),
		),
		huh.NewGroup(
			huh.NewInput().
				Key("tags").
				Title(i18n.T("form.tagsField")).
				Placeholder(i18n.T("form.tagsPlaceholder")).
				Value(&f.tags),
			huh.NewText().
				Key("links").
				Title(i18n.T("form.linksField")).
				Placeholder(i18n.T("form.linksPlaceholder")).
				Lines(3).
				Value(&f.links),
		),
	).WithTheme(huhTheme(theme)).WithShowHelp(true)

	f.form = form
	return f
}

func (f *formModel) init() tea.Cmd {
	return f.form.Init()
}

func (f *formModel) setSize(w, h int) {
	f.form = f.form.WithWidth(clamp(w-4, 20, 100)).WithHeight(clamp(h-2, 8, 40))
}

// update advances the underlying huh form.
func (f *formModel) update(msg tea.Msg) tea.Cmd {
	form, cmd := f.form.Update(msg)
	if ff, ok := form.(*huh.Form); ok {
		f.form = ff
	}
	return cmd
}

func (f *formModel) view() string {
	title := i18n.T("tui.form.new")
	if f.editing {
		title = i18n.T("tui.form.edit")
	}
	return f.theme.Title.Render(title) + "\n\n" + f.form.View()
}

func (f *formModel) state() huh.FormState { return f.form.State }

// entry assembles the collected values into a model.Entry. OccurredAt falls
// back to now if parsing somehow fails (validation should prevent that).
func (f *formModel) entry() model.Entry {
	occurred, err := time.Parse(dateLayout, strings.TrimSpace(f.date))
	if err != nil {
		occurred = time.Now()
	}
	return model.Entry{
		ID:          f.id,
		Title:       strings.TrimSpace(f.title),
		Description: strings.TrimSpace(f.description),
		OccurredAt:  occurred,
		Category:    f.category,
		Impact:      strings.TrimSpace(f.impact),
		Project:     strings.TrimSpace(f.project),
		Tags:        parseTags(f.tags),
		Links:       parseLinks(f.links),
		CreatedAt:   f.createdAt,
	}
}

// --- parsing helpers --------------------------------------------------------

func parseTags(s string) []model.Tag {
	var tags []model.Tag
	seen := map[string]bool{}
	for _, part := range strings.Split(s, ",") {
		name := strings.TrimSpace(part)
		if name == "" || seen[strings.ToLower(name)] {
			continue
		}
		seen[strings.ToLower(name)] = true
		tags = append(tags, model.Tag{Name: name})
	}
	return tags
}

func parseLinks(s string) []model.Link {
	var links []model.Link
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		label, url := line, line
		if i := strings.Index(line, "|"); i >= 0 {
			label = strings.TrimSpace(line[:i])
			url = strings.TrimSpace(line[i+1:])
		}
		if url == "" {
			continue
		}
		links = append(links, model.Link{Label: label, URL: url})
	}
	return links
}

func linksToText(links []model.Link) string {
	var b strings.Builder
	for i, l := range links {
		if i > 0 {
			b.WriteString("\n")
		}
		if l.Label != "" && l.Label != l.URL {
			b.WriteString(l.Label + " | " + l.URL)
		} else {
			b.WriteString(l.URL)
		}
	}
	return b.String()
}

// huhTheme adapts skald's palette onto a huh form theme.
func huhTheme(t *styles.Theme) *huh.Theme {
	ht := huh.ThemeBase()
	ht.Focused.Title = ht.Focused.Title.Foreground(t.Palette.Primary).Bold(true)
	ht.Focused.Base = ht.Focused.Base.BorderForeground(t.Palette.Primary)
	ht.Focused.SelectSelector = ht.Focused.SelectSelector.Foreground(t.Palette.Primary)
	ht.Focused.SelectedOption = ht.Focused.SelectedOption.Foreground(t.Palette.Secondary)
	ht.Focused.TextInput.Cursor = ht.Focused.TextInput.Cursor.Foreground(t.Palette.Secondary)
	ht.Focused.TextInput.Prompt = ht.Focused.TextInput.Prompt.Foreground(t.Palette.Primary)
	ht.Blurred.Title = ht.Blurred.Title.Foreground(t.Palette.Muted)
	return ht
}
