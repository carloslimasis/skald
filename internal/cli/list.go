package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
	"github.com/spf13/cobra"

	"github.com/carloslimasis/skald/internal/model"
)

func newListCmd(repo model.Repository) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "Lista conquistas com filtros",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			filter, err := buildFilter(cmd)
			if err != nil {
				return err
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

	f := cmd.Flags()
	f.StringArray("category", nil, "filtra por categoria (pode repetir)")
	f.StringArray("tag", nil, "filtra por tag (pode repetir)")
	f.String("project", "", "filtra por projeto")
	f.String("from", "", "data inicial (AAAA-MM-DD)")
	f.String("to", "", "data final (AAAA-MM-DD)")
	f.Int("limit", 0, "número máximo de resultados (0 = todos)")
	f.StringP("search", "s", "", "busca em texto completo")
	f.Bool("json", false, "saída em JSON")
	return cmd
}

// buildFilter assembles a model.Filter from the list/search flag set. Not all
// flags are registered on every command; missing flags resolve to their zero
// value.
func buildFilter(cmd *cobra.Command) (model.Filter, error) {
	f := cmd.Flags()
	var filter model.Filter

	if catStrs, err := f.GetStringArray("category"); err == nil {
		for _, cs := range catStrs {
			if strings.TrimSpace(cs) == "" {
				continue
			}
			cat, err := model.ParseCategory(cs)
			if err != nil {
				return model.Filter{}, err
			}
			filter.Categories = append(filter.Categories, cat)
		}
	}

	if tags, err := f.GetStringArray("tag"); err == nil {
		filter.Tags = tagsFilter(tags)
	}
	if project, err := f.GetString("project"); err == nil {
		filter.Project = project
	}
	if search, err := f.GetString("search"); err == nil {
		filter.Query = search
	}
	if limit, err := f.GetInt("limit"); err == nil {
		filter.Limit = limit
	}

	if fromStr, err := f.GetString("from"); err == nil && fromStr != "" {
		t, err := parseDate(fromStr)
		if err != nil {
			return model.Filter{}, err
		}
		filter.From = &t
	}
	if toStr, err := f.GetString("to"); err == nil && toStr != "" {
		t, err := parseDate(toStr)
		if err != nil {
			return model.Filter{}, err
		}
		filter.To = &t
	}

	return filter, nil
}

func tagsFilter(raw []string) []string {
	out := make([]string, 0, len(raw))
	for _, r := range raw {
		r = strings.TrimSpace(r)
		if r != "" {
			out = append(out, r)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func writeJSON(w io.Writer, entries []model.Entry) error {
	out := make([]jsonEntry, 0, len(entries))
	for _, e := range entries {
		out = append(out, toJSONEntry(e))
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}

func renderTable(w io.Writer, entries []model.Entry) {
	if len(entries) == 0 {
		fmt.Fprintln(w, "Nenhuma conquista encontrada.")
		return
	}

	t := table.New().
		Border(lipgloss.NormalBorder()).
		BorderStyle(lipgloss.NewStyle().Foreground(lipgloss.Color("240"))).
		Headers("ID", "DATA", "CATEGORIA", "TÍTULO", "PROJETO", "TAGS")

	for _, e := range entries {
		t.Row(
			fmt.Sprintf("%d", e.ID),
			e.OccurredAt.Format(dateLayout),
			e.Category.Label(),
			e.Title,
			e.Project,
			strings.Join(e.TagNames(), ", "),
		)
	}

	fmt.Fprintln(w, t.Render())
}
