package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"time"

	"github.com/spf13/cobra"

	"github.com/carloslimasis/skald/internal/i18n"
	"github.com/carloslimasis/skald/internal/model"
)

func newStatsCmd(repo model.Repository) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "stats",
		Short: i18n.T("cmd.stats.short"),
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			stats, err := repo.Stats(cmd.Context())
			if err != nil {
				return err
			}
			if asJSON, _ := cmd.Flags().GetBool("json"); asJSON {
				return writeStatsJSON(cmd.OutOrStdout(), stats)
			}
			renderStats(cmd.OutOrStdout(), stats)
			return nil
		},
	}
	cmd.Flags().Bool("json", false, i18n.T("flag.json"))
	return cmd
}

// jsonStats mirrors model.Stats with stable JSON field names and dates
// serialized as AAAA-MM-DD.
type jsonStats struct {
	Total         int                    `json:"total"`
	ByCategory    map[model.Category]int `json:"byCategory"`
	ByProject     map[string]int         `json:"byProject"`
	ByMonth       map[string]int         `json:"byMonth"`
	FirstEntry    string                 `json:"firstEntry,omitempty"`
	LastEntry     string                 `json:"lastEntry,omitempty"`
	CurrentStreak int                    `json:"currentStreakWeeks"`
	LongestStreak int                    `json:"longestStreakWeeks"`
}

func writeStatsJSON(w io.Writer, s model.Stats) error {
	fmtDate := func(t *time.Time) string {
		if t == nil {
			return ""
		}
		return t.Format(dateLayout)
	}
	out := jsonStats{
		Total:         s.Total,
		ByCategory:    s.ByCategory,
		ByProject:     s.ByProject,
		ByMonth:       s.ByMonth,
		FirstEntry:    fmtDate(s.FirstEntry),
		LastEntry:     fmtDate(s.LastEntry),
		CurrentStreak: s.CurrentStreak,
		LongestStreak: s.LongestStreak,
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}

func renderStats(w io.Writer, s model.Stats) {
	fmt.Fprintln(w, i18n.T("stats.total", map[string]any{"Count": s.Total}))

	if s.FirstEntry != nil {
		fmt.Fprintln(w, i18n.T("stats.first", map[string]any{"Date": s.FirstEntry.Format(dateLayout)}))
	}
	if s.LastEntry != nil {
		fmt.Fprintln(w, i18n.T("stats.last", map[string]any{"Date": s.LastEntry.Format(dateLayout)}))
	}

	fmt.Fprintln(w, i18n.N("stats.currentStreak", s.CurrentStreak))
	fmt.Fprintln(w, i18n.N("stats.longestStreak", s.LongestStreak))

	if len(s.ByCategory) > 0 {
		fmt.Fprintln(w, "\n"+i18n.T("stats.byCategory"))
		for _, cat := range model.AllCategories() {
			if n, ok := s.ByCategory[cat]; ok {
				fmt.Fprintf(w, "  %-24s %d\n", cat.Label(), n)
			}
		}
	}

	if len(s.ByProject) > 0 {
		fmt.Fprintln(w, "\n"+i18n.T("stats.byProject"))
		projects := make([]string, 0, len(s.ByProject))
		for p := range s.ByProject {
			projects = append(projects, p)
		}
		sort.Slice(projects, func(i, j int) bool {
			if s.ByProject[projects[i]] != s.ByProject[projects[j]] {
				return s.ByProject[projects[i]] > s.ByProject[projects[j]]
			}
			return projects[i] < projects[j]
		})
		for _, p := range projects {
			name := p
			if name == "" {
				name = i18n.T("stats.noProject")
			}
			fmt.Fprintf(w, "  %-24s %d\n", name, s.ByProject[p])
		}
	}
}
