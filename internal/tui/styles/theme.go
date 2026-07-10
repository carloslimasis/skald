// Package styles defines skald's TUI colour theme and reusable lipgloss
// styles. Everything visual funnels through a single Theme value so the views
// stay consistent and re-themeable.
package styles

import (
	"github.com/charmbracelet/lipgloss"

	"github.com/carloslimasis/skald/internal/model"
)

// Palette holds the raw colours the theme is built from. Values are tuned for
// dark terminals but use adaptive colours where a light terminal would
// otherwise wash the element out.
type Palette struct {
	Primary   lipgloss.Color // brand accent (violet)
	Secondary lipgloss.Color // lighter tone of the same hue
	Text      lipgloss.Color
	Muted     lipgloss.Color
	Subtle    lipgloss.Color
	Surface   lipgloss.Color
	Border    lipgloss.Color
	Success   lipgloss.Color
	Danger    lipgloss.Color
	Warning   lipgloss.Color
}

// Theme bundles the palette with derived, ready-to-use styles.
type Theme struct {
	Palette Palette

	// Chrome.
	Title      lipgloss.Style
	Subtitle   lipgloss.Style
	Header     lipgloss.Style
	Help       lipgloss.Style
	StatusBar  lipgloss.Style
	StatusInfo lipgloss.Style
	StatusErr  lipgloss.Style
	Panel      lipgloss.Style

	// Content.
	Key     lipgloss.Style
	Value   lipgloss.Style
	Faint   lipgloss.Style
	Accent  lipgloss.Style
	Confirm lipgloss.Style
	Badge   lipgloss.Style
}

// DefaultTheme returns skald's built-in "monochrome violet" theme: a single
// hue expressed as a tonal ramp, with different tones assigned to different
// components for a calm, cohesive look.
func DefaultTheme() *Theme {
	p := Palette{
		Primary:   lipgloss.Color("#A78BFA"), // brand / accent (violet 300)
		Secondary: lipgloss.Color("#B29CF9"), // lighter accent — breadcrumb, sort, tags
		Text:      lipgloss.Color("#E7E3F4"), // primary text (violet-tinted near-white)
		Muted:     lipgloss.Color("#9E95C0"), // secondary text
		Subtle:    lipgloss.Color("#6E6790"), // faint text, dividers
		Surface:   lipgloss.Color("#1E1B2E"), // panels, header band
		Border:    lipgloss.Color("#39324F"), // borders
		Success:   lipgloss.Color("#C4B5FD"), // lighter violet tone
		Danger:    lipgloss.Color("#D6BBFB"), // brightest violet (attention)
		Warning:   lipgloss.Color("#8E79E8"), // deeper violet tone
	}
	return newTheme(p)
}

func newTheme(p Palette) *Theme {
	t := &Theme{Palette: p}

	t.Title = lipgloss.NewStyle().
		Foreground(p.Primary).
		Bold(true)

	t.Subtitle = lipgloss.NewStyle().
		Foreground(p.Muted)

	t.Header = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#12131A")).
		Background(p.Primary).
		Bold(true).
		Padding(0, 1)

	t.Help = lipgloss.NewStyle().
		Foreground(p.Subtle)

	t.StatusBar = lipgloss.NewStyle().
		Foreground(p.Muted).
		Padding(0, 1)

	t.StatusInfo = lipgloss.NewStyle().
		Foreground(p.Secondary)

	t.StatusErr = lipgloss.NewStyle().
		Foreground(p.Danger).
		Bold(true)

	t.Panel = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(p.Border).
		Padding(1, 2)

	t.Key = lipgloss.NewStyle().
		Foreground(p.Secondary).
		Bold(true)

	t.Value = lipgloss.NewStyle().
		Foreground(p.Text)

	t.Faint = lipgloss.NewStyle().
		Foreground(p.Subtle)

	t.Accent = lipgloss.NewStyle().
		Foreground(p.Primary).
		Bold(true)

	t.Confirm = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(p.Danger).
		Foreground(p.Text).
		Padding(1, 3)

	t.Badge = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#12131A")).
		Padding(0, 1).
		Bold(true)

	return t
}

// CategoryColor maps a category to a distinct tone of the theme's single hue,
// forming a light→deep violet ramp so categories stay distinguishable while the
// palette remains monochromatic.
func (t *Theme) CategoryColor(c model.Category) lipgloss.Color {
	switch c {
	case model.CategoryDelivery:
		return lipgloss.Color("#D3C4FC") // lightest violet
	case model.CategoryImpact:
		return lipgloss.Color("#B69BF6")
	case model.CategoryLearning:
		return lipgloss.Color("#9A78F0")
	case model.CategoryCollaboration:
		return lipgloss.Color("#7E56E8") // deepest violet
	default:
		return t.Palette.Muted
	}
}

// CategoryBadge renders a coloured pill for a category label.
func (t *Theme) CategoryBadge(c model.Category) string {
	return t.Badge.Background(t.CategoryColor(c)).Render(c.Label())
}

// TagChip renders a single tag as a subtle filled chip.
func (t *Theme) TagChip(name string) string {
	return lipgloss.NewStyle().
		Foreground(t.Palette.Secondary).
		Background(t.Palette.Surface).
		Padding(0, 1).
		Render("#" + name)
}
