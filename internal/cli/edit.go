package cli

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/carloslimasis/skald/internal/i18n"
	"github.com/carloslimasis/skald/internal/model"
)

func newEditCmd(repo model.Repository) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "edit <id>",
		Short: i18n.T("cmd.edit.short"),
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.ParseInt(args[0], 10, 64)
			if err != nil {
				return errors.New(i18n.T("err.invalidID", map[string]any{"Value": strconv.Quote(args[0])}))
			}

			e, err := repo.Get(cmd.Context(), id)
			if err != nil {
				return err
			}

			f := cmd.Flags()
			if f.Changed("title") {
				e.Title, _ = f.GetString("title")
			}
			if f.Changed("desc") {
				e.Description, _ = f.GetString("desc")
			}
			if f.Changed("date") {
				dateStr, _ := f.GetString("date")
				t, err := parseDate(dateStr)
				if err != nil {
					return err
				}
				e.OccurredAt = t
			}
			if f.Changed("category") {
				categoryStr, _ := f.GetString("category")
				cat, err := model.ParseCategory(categoryStr)
				if err != nil {
					return err
				}
				e.Category = cat
			}
			if f.Changed("impact") {
				e.Impact, _ = f.GetString("impact")
			}
			if f.Changed("project") {
				e.Project, _ = f.GetString("project")
			}
			if f.Changed("tag") {
				names, _ := f.GetStringArray("tag")
				e.Tags = tagsFromNames(names)
			}
			if f.Changed("link") {
				raw, _ := f.GetStringArray("link")
				links, err := linksFromFlags(raw)
				if err != nil {
					return err
				}
				e.Links = links
			}

			if err := e.Validate(); err != nil {
				return err
			}
			if err := repo.Update(cmd.Context(), e); err != nil {
				return err
			}

			fmt.Fprintln(cmd.OutOrStdout(), i18n.T("msg.entryUpdated", map[string]any{"ID": e.ID, "Title": e.Title}))
			return nil
		},
	}

	registerEntryFlags(cmd)
	return cmd
}
