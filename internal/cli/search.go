package cli

import (
	"strings"

	"github.com/spf13/cobra"

	"github.com/carloslimasis/skald/internal/model"
)

func newSearchCmd(repo model.Repository) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "search <query>",
		Short: "Busca conquistas por texto completo (FTS)",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			query := strings.Join(args, " ")

			filter := model.Filter{Query: query}
			if limit, err := cmd.Flags().GetInt("limit"); err == nil {
				filter.Limit = limit
			}

			entries, err := repo.List(cmd.Context(), filter)
			if err != nil {
				return err
			}

			asJSON, _ := cmd.Flags().GetBool("json")
			if asJSON {
				return writeJSON(cmd.OutOrStdout(), entries)
			}
			renderTable(cmd.OutOrStdout(), entries)
			return nil
		},
	}

	cmd.Flags().Int("limit", 0, "número máximo de resultados (0 = todos)")
	cmd.Flags().Bool("json", false, "saída em JSON")
	return cmd
}
