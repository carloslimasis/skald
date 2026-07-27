package tui

import (
	"fmt"
	"sort"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/carloslimasis/skald/internal/i18n"
	"github.com/carloslimasis/skald/internal/model"
	"github.com/carloslimasis/skald/internal/tui/styles"
)

// dashboardModel renders aggregate stats: totals, per-category bars, top
// projects and streaks.
type dashboardModel struct {
	theme  *styles.Theme
	stats  model.Stats
	loaded bool
	width  int
	height int
}

func newDashboard(theme *styles.Theme) dashboardModel {
	return dashboardModel{theme: theme}
}

func (d *dashboardModel) setStats(s model.Stats) {
	d.stats = s
	d.loaded = true
}

func (d *dashboardModel) setSize(w, h int) {
	d.width, d.height = w, h
}

func (d dashboardModel) view() string {
	t := d.theme
	if !d.loaded {
		return t.Faint.Render(i18n.T("tui.loadingDashboard"))
	}
	if d.stats.Total == 0 {
		return t.Faint.Render(i18n.T("tui.dashboard.empty"))
	}

	var b strings.Builder
	b.WriteString(t.Title.Render(i18n.T("tui.dashboard.title")) + "\n\n")

	// Metric cards.
	b.WriteString(d.metricsRow() + "\n\n")

	// Category bars.
	b.WriteString(t.Key.Render(i18n.T("tui.dashboard.byCategory")) + "\n")
	b.WriteString(d.categoryBars() + "\n")

	// Top projects.
	if len(d.stats.ByProject) > 0 {
		b.WriteString("\n" + t.Key.Render(i18n.T("tui.dashboard.topProjects")) + "\n")
		b.WriteString(d.topProjects() + "\n")
	}

	return b.String()
}

func (d dashboardModel) metricsRow() string {
	t := d.theme
	card := func(label, value string, accent lipgloss.Color) string {
		return lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(accent).
			Padding(0, 2).
			Render(
				lipgloss.NewStyle().Foreground(accent).Bold(true).Render(value) + "\n" +
					t.Faint.Render(label),
			)
	}

	span := "—"
	if d.stats.FirstEntry != nil && d.stats.LastEntry != nil {
		span = fmt.Sprintf("%s → %s",
			fmtMonthYear(*d.stats.FirstEntry),
			fmtMonthYear(*d.stats.LastEntry))
	}

	cards := []string{
		card(i18n.T("tui.dashboard.entries"), fmt.Sprintf("%d", d.stats.Total), t.Palette.Primary),
		card(i18n.T("tui.dashboard.currentStreak"), fmt.Sprintf("%d", d.stats.CurrentStreak), t.Palette.Success),
		card(i18n.T("tui.dashboard.longestStreak"), fmt.Sprintf("%d", d.stats.LongestStreak), t.Palette.Warning),
		card(i18n.T("tui.dashboard.period"), span, t.Palette.Secondary),
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, joinWithGap(cards, "  ")...)
}

func (d dashboardModel) categoryBars() string {
	t := d.theme
	// Determine max for scaling and label width.
	maxCount := 0
	labelW := 0
	for _, c := range model.AllCategories() {
		if n := d.stats.ByCategory[c]; n > maxCount {
			maxCount = n
		}
		if w := lipgloss.Width(c.Label()); w > labelW {
			labelW = w
		}
	}
	if maxCount == 0 {
		maxCount = 1
	}

	barWidth := d.barWidth(labelW)
	var rows []string
	for _, c := range model.AllCategories() {
		n := d.stats.ByCategory[c]
		filled := 0
		if maxCount > 0 {
			filled = n * barWidth / maxCount
		}
		if n > 0 && filled == 0 {
			filled = 1
		}
		bar := lipgloss.NewStyle().Foreground(t.CategoryColor(c)).
			Render(strings.Repeat("█", filled)) +
			t.Faint.Render(strings.Repeat("░", barWidth-filled))
		label := lipgloss.NewStyle().Width(labelW).Foreground(t.CategoryColor(c)).Render(c.Label())
		rows = append(rows, fmt.Sprintf("%s  %s  %s", label, bar, t.Value.Render(fmt.Sprintf("%d", n))))
	}
	return strings.Join(rows, "\n")
}

func (d dashboardModel) topProjects() string {
	t := d.theme
	type kv struct {
		name string
		n    int
	}
	items := make([]kv, 0, len(d.stats.ByProject))
	for name, n := range d.stats.ByProject {
		items = append(items, kv{name, n})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].n != items[j].n {
			return items[i].n > items[j].n
		}
		return items[i].name < items[j].name
	})
	if len(items) > 5 {
		items = items[:5]
	}
	var rows []string
	for _, it := range items {
		name := it.name
		if name == "" {
			name = i18n.T("tui.dashboard.noProject")
		}
		rows = append(rows, "  "+t.Accent.Render("•")+" "+t.Value.Render(name)+
			t.Faint.Render(fmt.Sprintf("  (%d)", it.n)))
	}
	return strings.Join(rows, "\n")
}

// barWidth computes a sensible bar length from the available width.
func (d dashboardModel) barWidth(labelW int) int {
	avail := d.width - labelW - 12
	switch {
	case avail < 10:
		return 10
	case avail > 40:
		return 40
	default:
		return avail
	}
}

// joinWithGap interleaves a gap string between rendered blocks.
func joinWithGap(blocks []string, gap string) []string {
	if len(blocks) == 0 {
		return blocks
	}
	out := make([]string, 0, len(blocks)*2-1)
	for i, b := range blocks {
		if i > 0 {
			out = append(out, gap)
		}
		out = append(out, b)
	}
	return out
}
