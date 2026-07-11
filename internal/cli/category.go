package cli

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
	"github.com/spf13/cobra"

	"github.com/carloslimasis/skald/internal/model"
)

// slugRe constrains category slugs to a shell/URL-friendly shape.
var slugRe = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

func newCategoryCmd(repo model.Repository) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "category",
		Short: "Gerencia as categorias do brag document",
		Long: "Lista, cria, renomeia e remove categorias.\n" +
			"As conquistas existentes acompanham renomeações; a remoção de uma categoria\n" +
			"em uso exige --reassign para indicar quem absorve as conquistas.",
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
		Short: "Lista as categorias",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cats, err := repo.Categories(cmd.Context())
			if err != nil {
				return err
			}

			t := table.New().
				Border(lipgloss.NormalBorder()).
				BorderStyle(lipgloss.NewStyle().Foreground(lipgloss.Color("240"))).
				Headers("SLUG", "RÓTULO", "ALIASES", "CONQUISTAS")
			for _, ci := range cats {
				n, err := repo.Count(cmd.Context(), model.Filter{Categories: []model.Category{ci.Slug}})
				if err != nil {
					return err
				}
				t.Row(string(ci.Slug), ci.Label, strings.Join(ci.Aliases, ", "), fmt.Sprintf("%d", n))
			}
			fmt.Fprintln(cmd.OutOrStdout(), t.Render())
			return nil
		},
	}
}

func newCategoryAddCmd(repo model.Repository) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "add <slug>",
		Short: "Cria uma nova categoria",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			slug := strings.ToLower(strings.TrimSpace(args[0]))
			if !slugRe.MatchString(slug) {
				return fmt.Errorf("slug inválido %q: use letras minúsculas, números e hífens (ex.: open-source)", args[0])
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
			fmt.Fprintf(cmd.OutOrStdout(), "Categoria %q criada (rótulo: %s).\n", slug, label)
			return nil
		},
	}
	cmd.Flags().String("label", "", "rótulo exibido (padrão: o slug capitalizado)")
	cmd.Flags().StringArray("alias", nil, "nome alternativo aceito em --category (pode repetir)")
	return cmd
}

func newCategoryRenameCmd(repo model.Repository) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "rename <slug> <novo-slug>",
		Short: "Renomeia uma categoria (as conquistas acompanham)",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			oldSlug := model.Category(strings.ToLower(strings.TrimSpace(args[0])))
			newSlug := strings.ToLower(strings.TrimSpace(args[1]))
			if !slugRe.MatchString(newSlug) {
				return fmt.Errorf("slug inválido %q: use letras minúsculas, números e hífens", args[1])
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
			fmt.Fprintf(cmd.OutOrStdout(), "Categoria %q renomeada para %q.\n", oldSlug, newSlug)
			return nil
		},
	}
	cmd.Flags().String("label", "", "novo rótulo exibido")
	cmd.Flags().StringArray("alias", nil, "substitui os aliases (pode repetir)")
	return cmd
}

func newCategoryRemoveCmd(repo model.Repository) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "rm <slug>",
		Short: "Remove uma categoria",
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
				fmt.Fprintf(cmd.OutOrStdout(), "Categoria %q removida; conquistas movidas para %q.\n", slug, reassign)
			} else {
				fmt.Fprintf(cmd.OutOrStdout(), "Categoria %q removida.\n", slug)
			}
			return nil
		},
	}
	cmd.Flags().String("reassign", "", "categoria que absorve as conquistas existentes")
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
