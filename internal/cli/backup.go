package cli

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/carloslimasis/skald/internal/model"
)

func newBackupCmd(repo model.Repository) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "backup",
		Short: "Exporta todas as conquistas como JSON (restaure com: import --format json)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			entries, err := repo.List(cmd.Context(), model.Filter{})
			if err != nil {
				return err
			}
			cats, err := repo.Categories(cmd.Context())
			if err != nil {
				return err
			}

			out := jsonBackup{Version: 2, Entries: make([]jsonEntry, 0, len(entries))}
			for _, ci := range cats {
				out.Categories = append(out.Categories, toJSONCategory(ci))
			}
			for _, e := range entries {
				out.Entries = append(out.Entries, toJSONEntry(e))
			}

			data, err := json.MarshalIndent(out, "", "  ")
			if err != nil {
				return err
			}
			data = append(data, '\n')

			output, _ := cmd.Flags().GetString("output")
			if output == "" || output == "-" {
				_, err := cmd.OutOrStdout().Write(data)
				return err
			}

			if err := os.WriteFile(output, data, 0o644); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%d conquista(s) exportada(s) para %s\n", len(entries), output)
			return nil
		},
	}

	cmd.Flags().StringP("output", "o", "", "arquivo de destino (padrão: stdout)")
	return cmd
}
