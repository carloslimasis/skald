package cli

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/carloslimasis/skald/internal/model"
)

func newImportCmd(repo model.Repository) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "import",
		Short: "Importa conquistas de um arquivo JSON ou CSV (restaura backups)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			file, _ := cmd.Flags().GetString("file")
			format, _ := cmd.Flags().GetString("format")

			if file == "" {
				return fmt.Errorf("--file é obrigatório")
			}

			r, err := os.Open(file)
			if err != nil {
				return err
			}
			defer r.Close()

			var entries []model.Entry
			switch strings.ToLower(format) {
			case "json":
				entries, err = parseJSON(r)
			case "csv":
				entries, err = parseCSV(r)
			default:
				return fmt.Errorf("formato inválido %q: use json ou csv", format)
			}
			if err != nil {
				return err
			}

			imported := 0
			for i := range entries {
				e := entries[i]
				e.ID = 0 // let the store assign a fresh ID
				if err := e.Validate(); err != nil {
					return fmt.Errorf("entrada %d inválida: %w", i+1, err)
				}
				if err := repo.Create(cmd.Context(), &e); err != nil {
					return err
				}
				imported++
			}

			fmt.Fprintf(cmd.OutOrStdout(), "%d conquista(s) importada(s).\n", imported)
			return nil
		},
	}

	cmd.Flags().String("file", "", "arquivo de origem (obrigatório)")
	cmd.Flags().String("format", "json", "formato do arquivo: json ou csv")
	return cmd
}

func parseJSON(r io.Reader) ([]model.Entry, error) {
	var raw []jsonEntry
	if err := json.NewDecoder(r).Decode(&raw); err != nil {
		return nil, err
	}
	entries := make([]model.Entry, 0, len(raw))
	for i, je := range raw {
		e, err := je.toEntry()
		if err != nil {
			return nil, fmt.Errorf("entrada %d: %w", i+1, err)
		}
		entries = append(entries, e)
	}
	return entries, nil
}

// parseCSV reads a header row and maps columns by name. Recognized headers:
// title, description, occurred_at (or date), category, impact, project,
// tags (';'-separated), links (';'-separated, each "Label=url").
func parseCSV(r io.Reader) ([]model.Entry, error) {
	cr := csv.NewReader(r)
	cr.TrimLeadingSpace = true
	cr.FieldsPerRecord = -1

	records, err := cr.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(records) == 0 {
		return nil, nil
	}

	header := records[0]
	col := make(map[string]int, len(header))
	for i, h := range header {
		col[strings.ToLower(strings.TrimSpace(h))] = i
	}

	get := func(row []string, keys ...string) string {
		for _, k := range keys {
			if i, ok := col[k]; ok && i < len(row) {
				return strings.TrimSpace(row[i])
			}
		}
		return ""
	}

	entries := make([]model.Entry, 0, len(records)-1)
	for i, row := range records[1:] {
		je := jsonEntry{
			Title:       get(row, "title", "título", "titulo"),
			Description: get(row, "description", "descrição", "descricao"),
			OccurredAt:  get(row, "occurred_at", "date", "data"),
			Category:    get(row, "category", "categoria"),
			Impact:      get(row, "impact", "impacto"),
			Project:     get(row, "project", "projeto"),
		}
		if tags := get(row, "tags", "tag"); tags != "" {
			je.Tags = splitList(tags)
		}
		if links := get(row, "links", "link"); links != "" {
			for _, l := range splitList(links) {
				lk, err := parseLink(l)
				if err != nil {
					return nil, fmt.Errorf("linha %d: %w", i+2, err)
				}
				je.Links = append(je.Links, jsonLink{Label: lk.Label, URL: lk.URL})
			}
		}

		e, err := je.toEntry()
		if err != nil {
			return nil, fmt.Errorf("linha %d: %w", i+2, err)
		}
		entries = append(entries, e)
	}
	return entries, nil
}

func splitList(s string) []string {
	parts := strings.Split(s, ";")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
