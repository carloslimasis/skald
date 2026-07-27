package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/carloslimasis/skald/internal/i18n"
	"github.com/carloslimasis/skald/internal/model"
)

func newListCmd(repo model.Repository) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: i18n.T("cmd.list.short"),
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			filter, err := buildFilter(cmd)
			if err != nil {
				return err
			}

			entries, err := repo.List(cmd.Context(), filter)
			if err != nil {
				return err
			}

			asJSON, _ := cmd.Flags().GetBool("json")
			if asJSON {
				return writeJSON(cmd.OutOrStdout(), entries)
			}
			if len(entries) == 0 && cmd.Flags().NFlag() == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), i18n.T("msg.emptyTitle"))
				fmt.Fprintln(cmd.OutOrStdout(), i18n.T("msg.emptyHint"))
				return nil
			}
			renderTable(cmd.OutOrStdout(), entries)
			return nil
		},
	}

	f := cmd.Flags()
	f.StringArray("category", nil, i18n.T("flag.filterCategory"))
	f.StringArray("tag", nil, i18n.T("flag.filterTag"))
	f.String("project", "", i18n.T("flag.filterProject"))
	f.String("from", "", i18n.T("flag.from"))
	f.String("to", "", i18n.T("flag.to"))
	f.Int("limit", 0, i18n.T("flag.limit"))
	f.StringP("search", "s", "", i18n.T("flag.search"))
	f.Bool("json", false, i18n.T("flag.json"))
	return cmd
}

// buildFilter assembles a model.Filter from the list/search flag set. Not all
// flags are registered on every command; missing flags resolve to their zero
// value.
func buildFilter(cmd *cobra.Command) (model.Filter, error) {
	f := cmd.Flags()
	var filter model.Filter

	if catStrs, err := f.GetStringArray("category"); err == nil {
		for _, cs := range catStrs {
			if strings.TrimSpace(cs) == "" {
				continue
			}
			cat, err := model.ParseCategory(cs)
			if err != nil {
				return model.Filter{}, err
			}
			filter.Categories = append(filter.Categories, cat)
		}
	}

	if tags, err := f.GetStringArray("tag"); err == nil {
		filter.Tags = tagsFilter(tags)
	}
	if project, err := f.GetString("project"); err == nil {
		filter.Project = project
	}
	if search, err := f.GetString("search"); err == nil {
		filter.Query = search
	}
	if limit, err := f.GetInt("limit"); err == nil {
		filter.Limit = limit
	}

	if fromStr, err := f.GetString("from"); err == nil && fromStr != "" {
		t, err := parseDate(fromStr)
		if err != nil {
			return model.Filter{}, err
		}
		filter.From = &t
	}
	if toStr, err := f.GetString("to"); err == nil && toStr != "" {
		t, err := parseDate(toStr)
		if err != nil {
			return model.Filter{}, err
		}
		filter.To = &t
	}

	return filter, nil
}

func tagsFilter(raw []string) []string {
	out := make([]string, 0, len(raw))
	for _, r := range raw {
		r = strings.TrimSpace(r)
		if r != "" {
			out = append(out, r)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func writeJSON(w io.Writer, entries []model.Entry) error {
	out := make([]jsonEntry, 0, len(entries))
	for _, e := range entries {
		out = append(out, toJSONEntry(e))
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}

func renderTable(w io.Writer, entries []model.Entry) {
	if len(entries) == 0 {
		fmt.Fprintln(w, i18n.T("msg.noEntries"))
		return
	}

	rows := make([][]string, 0, len(entries))
	for _, e := range entries {
		rows = append(rows, []string{
			fmt.Sprintf("%d", e.ID),
			e.OccurredAt.Format(dateLayout),
			e.Category.Label(),
			e.Title,
			e.Project,
			strings.Join(e.TagNames(), ", "),
		})
	}
	fitRowsToTerminal(rows)

	t := table.New().
		Border(lipgloss.NormalBorder()).
		BorderStyle(lipgloss.NewStyle().Foreground(lipgloss.Color("240"))).
		Headers(tableHeaders()...)
	for _, r := range rows {
		t.Row(r...)
	}
	fmt.Fprintln(w, t.Render())
}

// Column indexes and shrink floors for fitRowsToTerminal. Title gives way
// first (it has the most slack), then project, then tags.
const (
	colTitle   = 3
	colProject = 4
	colTags    = 5
)

// fitRowsToTerminal truncates the flexible columns so the rendered table fits
// the terminal width. When stdout is not a terminal (piped/redirected), rows
// are left untouched so scripts get the full data.
func fitRowsToTerminal(rows [][]string) {
	termW, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil || termW <= 0 {
		return
	}
	fitRows(rows, termW)
}

// fitRows shrinks the title/project/tags columns until the table fits width.
func fitRows(rows [][]string, width int) {
	colW := make([]int, 6)
	headers := tableHeaders()
	for i, h := range headers {
		colW[i] = len([]rune(h))
	}
	for _, r := range rows {
		for i, cell := range r {
			if n := len([]rune(cell)); n > colW[i] {
				colW[i] = n
			}
		}
	}

	const borders = 7 // 6 columns → 7 vertical separators
	total := borders
	for _, cw := range colW {
		total += cw
	}
	overflow := total - width
	if overflow <= 0 {
		return
	}

	for _, target := range []struct {
		col   int
		floor int
	}{
		{colTitle, 24},
		{colProject, 12},
		{colTags, 8},
		{colTitle, 12},
	} {
		if overflow <= 0 {
			break
		}
		give := colW[target.col] - target.floor
		if give <= 0 {
			continue
		}
		if give > overflow {
			give = overflow
		}
		colW[target.col] -= give
		overflow -= give
	}

	for _, r := range rows {
		for _, col := range []int{colTitle, colProject, colTags} {
			r[col] = truncateCell(r[col], colW[col])
		}
	}
}

// truncateCell shortens s to w runes, ending with an ellipsis when trimmed.
func truncateCell(s string, w int) string {
	runes := []rune(s)
	if len(runes) <= w {
		return s
	}
	if w <= 1 {
		return "…"
	}
	return string(runes[:w-1]) + "…"
}

// tableHeaders returns the localized column headers for the entries table.
func tableHeaders() []string {
	return []string{
		i18n.T("table.id"),
		i18n.T("table.date"),
		i18n.T("table.category"),
		i18n.T("table.title"),
		i18n.T("table.project"),
		i18n.T("table.tags"),
	}
}
