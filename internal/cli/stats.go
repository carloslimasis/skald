package cli

import (
	"fmt"
	"io"
	"sort"

	"github.com/spf13/cobra"

	"github.com/carloslimasis/skald/internal/model"
)

func newStatsCmd(repo model.Repository) *cobra.Command {
	return &cobra.Command{
		Use:   "stats",
		Short: "Mostra um resumo agregado das conquistas",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			stats, err := repo.Stats(cmd.Context())
			if err != nil {
				return err
			}
			renderStats(cmd.OutOrStdout(), stats)
			return nil
		},
	}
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
