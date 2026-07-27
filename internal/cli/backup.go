package cli

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/carloslimasis/skald/internal/i18n"
	"github.com/carloslimasis/skald/internal/model"
)

func newBackupCmd(repo model.Repository) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "backup",
		Short: i18n.T("cmd.backup.short"),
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
			fmt.Fprintln(cmd.OutOrStdout(), i18n.N("msg.exported", len(entries), map[string]any{"Path": output}))
			return nil
		},
	}

	cmd.Flags().StringP("output", "o", "", i18n.T("flag.output"))
	return cmd
}
