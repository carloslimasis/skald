package cli

import (
	"bufio"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/carloslimasis/skald/internal/i18n"
	"github.com/carloslimasis/skald/internal/model"
)

func newRemoveCmd(repo model.Repository) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "rm <id>",
		Aliases: []string{"remove", "delete"},
		Short:   i18n.T("cmd.rm.short"),
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.ParseInt(args[0], 10, 64)
			if err != nil {
				return errors.New(i18n.T("err.invalidID", map[string]any{"Value": strconv.Quote(args[0])}))
			}

			e, err := repo.Get(cmd.Context(), id)
			if err != nil {
				return err
			}

			yes, _ := cmd.Flags().GetBool("yes")
			prompt := i18n.T("msg.confirmRemove", map[string]any{"ID": e.ID, "Title": e.Title})
			if !yes && !confirm(cmd, prompt) {
				fmt.Fprintln(cmd.OutOrStdout(), i18n.T("msg.cancelled"))
				return nil
			}

			if err := repo.Delete(cmd.Context(), id); err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), i18n.T("msg.entryRemoved", map[string]any{"ID": id}))
			return nil
		},
	}

	cmd.Flags().BoolP("yes", "y", false, i18n.T("flag.yes"))
	return cmd
}

// confirm prints the already-localized prompt (which carries its own [y/N]
// hint) and reads an answer. Affirmative words from every supported language
// are accepted, so a pt-BR user typing "s" on an English interface still works.
func confirm(cmd *cobra.Command, prompt string) bool {
	fmt.Fprint(cmd.OutOrStdout(), prompt)
	reader := bufio.NewReader(cmd.InOrStdin())
	line, err := reader.ReadString('\n')
	if err != nil && line == "" {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(line)) {
	case "s", "sim", "y", "yes":
		return true
	default:
		return false
	}
}
