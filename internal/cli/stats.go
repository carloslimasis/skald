package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"time"

	"github.com/spf13/cobra"

	"github.com/carloslimasis/skald/internal/model"
)

func newStatsCmd(repo model.Repository) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "stats",
		Short: "Mostra um resumo agregado das conquistas",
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
	cmd.Flags().Bool("json", false, "saída em JSON")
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
	fmt.Fprintf(w, "Total de conquistas: %d\n", s.Total)

	if s.FirstEntry != nil {
		fmt.Fprintf(w, "Primeira: %s\n", s.FirstEntry.Format(dateLayout))
	}
	if s.LastEntry != nil {
		fmt.Fprintf(w, "Última:   %s\n", s.LastEntry.Format(dateLayout))
	}

	fmt.Fprintf(w, "Sequência atual:  %d semana(s)\n", s.CurrentStreak)
	fmt.Fprintf(w, "Maior sequência:  %d semana(s)\n", s.LongestStreak)

	if len(s.ByCategory) > 0 {
		fmt.Fprintln(w, "\nPor categoria:")
		for _, cat := range model.AllCategories() {
			if n, ok := s.ByCategory[cat]; ok {
				fmt.Fprintf(w, "  %-24s %d\n", cat.Label(), n)
			}
		}
	}

	if len(s.ByProject) > 0 {
		fmt.Fprintln(w, "\nPor projeto:")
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
				name = "(sem projeto)"
			}
			fmt.Fprintf(w, "  %-24s %d\n", name, s.ByProject[p])
		}
	}
}
