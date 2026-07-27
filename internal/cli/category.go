package cli

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
	"github.com/spf13/cobra"

	"github.com/carloslimasis/skald/internal/i18n"
	"github.com/carloslimasis/skald/internal/model"
)

// slugRe constrains category slugs to a shell/URL-friendly shape.
var slugRe = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

func newCategoryCmd(repo model.Repository) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "category",
		Short: i18n.T("cmd.category.short"),
		Long:  i18n.T("cmd.category.long"),
	}
	cmd.AddCommand(
		newCategoryListCmd(repo),
		newCategoryAddCmd(repo),
		newCategoryRenameCmd(repo),
		newCategoryRemoveCmd(repo),
	)
	return cmd
}

func newCategoryListCmd(repo model.Repository) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: i18n.T("cmd.categoryList.short"),
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cats, err := repo.Categories(cmd.Context())
			if err != nil {
				return err
			}

			t := table.New().
				Border(lipgloss.NormalBorder()).
				BorderStyle(lipgloss.NewStyle().Foreground(lipgloss.Color("240"))).
				Headers(i18n.T("table.slug"), i18n.T("table.label"), i18n.T("table.aliases"), i18n.T("table.entries"))
			for _, ci := range cats {
				n, err := repo.Count(cmd.Context(), model.Filter{Categories: []model.Category{ci.Slug}})
				if err != nil {
					return err
				}
				t.Row(string(ci.Slug), ci.DisplayLabel(), strings.Join(ci.Aliases, ", "), fmt.Sprintf("%d", n))
			}
			fmt.Fprintln(cmd.OutOrStdout(), t.Render())
			return nil
		},
	}
}

func newCategoryAddCmd(repo model.Repository) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "add <slug>",
		Short: i18n.T("cmd.categoryAdd.short"),
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			slug := strings.ToLower(strings.TrimSpace(args[0]))
			if !slugRe.MatchString(slug) {
				return errors.New(i18n.T("err.invalidSlug", map[string]any{"Value": strconv.Quote(args[0])}))
			}

			label, _ := cmd.Flags().GetString("label")
			if strings.TrimSpace(label) == "" {
				label = strings.ToUpper(slug[:1]) + slug[1:]
			}
			aliases, _ := cmd.Flags().GetStringArray("alias")

			info := model.CategoryInfo{Slug: model.Category(slug), Label: label, Aliases: normalizeAliases(aliases)}
			if err := repo.CreateCategory(cmd.Context(), info); err != nil {
				return err
			}
			model.ReloadCategories()
			fmt.Fprintln(cmd.OutOrStdout(), i18n.T("msg.categoryCreated", map[string]any{"Slug": strconv.Quote(slug), "Label": label}))
			return nil
		},
	}
	cmd.Flags().String("label", "", i18n.T("flag.categoryLabel"))
	cmd.Flags().StringArray("alias", nil, i18n.T("flag.categoryAlias"))
	return cmd
}

func newCategoryRenameCmd(repo model.Repository) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "rename <slug> <new-slug>",
		Short: i18n.T("cmd.categoryRename.short"),
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			oldSlug := model.Category(strings.ToLower(strings.TrimSpace(args[0])))
			newSlug := strings.ToLower(strings.TrimSpace(args[1]))
			if !slugRe.MatchString(newSlug) {
				return errors.New(i18n.T("err.invalidSlug", map[string]any{"Value": strconv.Quote(args[1])}))
			}

			cats, err := repo.Categories(cmd.Context())
			if err != nil {
				return err
			}
			var current *model.CategoryInfo
			for i := range cats {
				if cats[i].Slug == oldSlug {
					current = &cats[i]
					break
				}
			}
			if current == nil {
				return model.ErrCategoryNotFound
			}

			updated := *current
			updated.Slug = model.Category(newSlug)
			if label, _ := cmd.Flags().GetString("label"); strings.TrimSpace(label) != "" {
				updated.Label = label
			}
			if aliases, _ := cmd.Flags().GetStringArray("alias"); cmd.Flags().Changed("alias") {
				updated.Aliases = normalizeAliases(aliases)
			}

			if err := repo.UpdateCategory(cmd.Context(), oldSlug, updated); err != nil {
				return err
			}
			model.ReloadCategories()
			fmt.Fprintln(cmd.OutOrStdout(), i18n.T("msg.categoryRenamed", map[string]any{"Old": strconv.Quote(string(oldSlug)), "New": strconv.Quote(newSlug)}))
			return nil
		},
	}
	cmd.Flags().String("label", "", i18n.T("flag.categoryLabelNew"))
	cmd.Flags().StringArray("alias", nil, i18n.T("flag.categoryAliasReplace"))
	return cmd
}

func newCategoryRemoveCmd(repo model.Repository) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "rm <slug>",
		Short: i18n.T("cmd.categoryRm.short"),
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			slug := model.Category(strings.ToLower(strings.TrimSpace(args[0])))
			reassignStr, _ := cmd.Flags().GetString("reassign")

			var reassign model.Category
			if reassignStr != "" {
				c, err := model.ParseCategory(reassignStr)
				if err != nil {
					return err
				}
				reassign = c
			}

			if err := repo.DeleteCategory(cmd.Context(), slug, reassign); err != nil {
				return err
			}
			model.ReloadCategories()
			if reassign != "" {
				fmt.Fprintln(cmd.OutOrStdout(), i18n.T("msg.categoryRemovedReassigned", map[string]any{"Slug": strconv.Quote(string(slug)), "Target": strconv.Quote(string(reassign))}))
			} else {
				fmt.Fprintln(cmd.OutOrStdout(), i18n.T("msg.categoryRemoved", map[string]any{"Slug": strconv.Quote(string(slug))}))
			}
			return nil
		},
	}
	cmd.Flags().String("reassign", "", i18n.T("flag.reassign"))
	return cmd
}

func normalizeAliases(raw []string) []string {
	out := make([]string, 0, len(raw))
	for _, a := range raw {
		if a = strings.ToLower(strings.TrimSpace(a)); a != "" {
			out = append(out, a)
		}
	}
	return out
}
