package cli

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/carloslimasis/skald/internal/model"
)

func newAddCmd(repo model.Repository) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "add",
		Short: "Registra uma nova conquista",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			f := cmd.Flags()

			title, _ := f.GetString("title")
			desc, _ := f.GetString("desc")
			dateStr, _ := f.GetString("date")
			categoryStr, _ := f.GetString("category")
			impact, _ := f.GetString("impact")
			project, _ := f.GetString("project")
			tagNames, _ := f.GetStringArray("tag")
			linkRaw, _ := f.GetStringArray("link")

			occurredAt := time.Now()
			if dateStr != "" {
				t, err := parseDate(dateStr)
				if err != nil {
					return err
				}
				occurredAt = t
			}

			cat, err := model.ParseCategory(categoryStr)
			if err != nil {
				return err
			}

			links, err := linksFromFlags(linkRaw)
			if err != nil {
				return err
			}

			e := &model.Entry{
				Title:       title,
				Description: desc,
				OccurredAt:  occurredAt,
				Category:    cat,
				Impact:      impact,
				Project:     project,
				Tags:        tagsFromNames(tagNames),
				Links:       links,
			}

			if err := e.Validate(); err != nil {
				return err
			}
			if err := repo.Create(cmd.Context(), e); err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Conquista #%d registrada: %s\n", e.ID, e.Title)
			return nil
		},
	}

	registerEntryFlags(cmd)
	return cmd
}
