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
	Secondary lipgloss.Color // secondary accent (cyan)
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

// DefaultTheme returns skald's built-in "midnight violet" theme.
func DefaultTheme() *Theme {
	p := Palette{
		Primary:   lipgloss.Color("#A78BFA"),
		Secondary: lipgloss.Color("#22D3EE"),
		Text:      lipgloss.Color("#E5E7EB"),
		Muted:     lipgloss.Color("#9CA3AF"),
		Subtle:    lipgloss.Color("#6B7280"),
		Surface:   lipgloss.Color("#1F2130"),
		Border:    lipgloss.Color("#3B3F54"),
		Success:   lipgloss.Color("#34D399"),
		Danger:    lipgloss.Color("#F87171"),
		Warning:   lipgloss.Color("#FBBF24"),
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

// CategoryColor maps a category to its signature accent colour.
func (t *Theme) CategoryColor(c model.Category) lipgloss.Color {
	switch c {
	case model.CategoryDelivery:
		return lipgloss.Color("#60A5FA") // blue
	case model.CategoryImpact:
		return lipgloss.Color("#34D399") // green
	case model.CategoryLearning:
		return lipgloss.Color("#FBBF24") // amber
	case model.CategoryCollaboration:
		return lipgloss.Color("#F472B6") // pink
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
