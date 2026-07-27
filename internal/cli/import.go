package cli

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/carloslimasis/skald/internal/i18n"
	"github.com/carloslimasis/skald/internal/model"
)

func newImportCmd(repo model.Repository) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "import",
		Short: i18n.T("cmd.import.short"),
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			file, _ := cmd.Flags().GetString("file")
			format, _ := cmd.Flags().GetString("format")

			if file == "" {
				return errors.New(i18n.T("err.fileRequired"))
			}

			r, err := os.Open(file)
			if err != nil {
				return err
			}
			defer r.Close()

			var raw []jsonEntry
			var categories []model.CategoryInfo
			switch strings.ToLower(format) {
			case "json":
				categories, raw, err = parseJSON(r)
			case "csv":
				raw, err = parseCSV(r)
			default:
				return errors.New(i18n.T("err.invalidFormat", map[string]any{"Value": strconv.Quote(format)}))
			}
			if err != nil {
				return err
			}

			// Restore custom categories BEFORE converting entries: category
			// validation happens at conversion time, so the restored set must
			// already be in place. Existing categories are simply kept.
			createdCats := 0
			for _, ci := range categories {
				switch err := repo.CreateCategory(cmd.Context(), ci); {
				case err == nil:
					createdCats++
				case errors.Is(err, model.ErrCategoryExists):
					// already present — nothing to do
				default:
					return err
				}
			}
			if createdCats > 0 {
				model.ReloadCategories()
				fmt.Fprintln(cmd.OutOrStdout(), i18n.N("msg.categoriesRestored", createdCats))
			}

			imported := 0
			for i, je := range raw {
				e, err := je.toEntry()
				if err != nil {
					return fmt.Errorf("%s", i18n.T("err.entryIndex", map[string]any{"Index": i + 1, "Err": err}))
				}
				e.ID = 0 // let the store assign a fresh ID
				if err := e.Validate(); err != nil {
					return fmt.Errorf("%s", i18n.T("err.entryInvalid", map[string]any{"Index": i + 1, "Err": err}))
				}
				if err := repo.Create(cmd.Context(), &e); err != nil {
					return err
				}
				imported++
			}

			fmt.Fprintln(cmd.OutOrStdout(), i18n.N("msg.imported", imported))
			return nil
		},
	}

	cmd.Flags().String("file", "", i18n.T("flag.file"))
	cmd.Flags().String("format", "json", i18n.T("flag.format"))
	return cmd
}

// parseJSON accepts both backup shapes: the current jsonBackup document
// (object with categories + entries) and the legacy bare array of entries.
// Entries are returned raw (unconverted) so the caller can restore categories
// before category validation happens.
func parseJSON(r io.Reader) ([]model.CategoryInfo, []jsonEntry, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, nil, err
	}

	var raw []jsonEntry
	var cats []model.CategoryInfo
	trimmed := strings.TrimSpace(string(data))
	if strings.HasPrefix(trimmed, "{") {
		var doc jsonBackup
		if err := json.Unmarshal(data, &doc); err != nil {
			return nil, nil, err
		}
		raw = doc.Entries
		for _, jc := range doc.Categories {
			cats = append(cats, jc.toCategoryInfo())
		}
	} else {
		if err := json.Unmarshal(data, &raw); err != nil {
			return nil, nil, err
		}
	}
	return cats, raw, nil
}

// parseCSV reads a header row and maps columns by name. Recognized headers:
// title, description, occurred_at (or date), category, impact, project,
// tags (';'-separated), links (';'-separated, each "Label=url").
func parseCSV(r io.Reader) ([]jsonEntry, error) {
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

	entries := make([]jsonEntry, 0, len(records)-1)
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
					return nil, fmt.Errorf("%s", i18n.T("err.lineIndex", map[string]any{"Line": i + 2, "Err": err}))
				}
				je.Links = append(je.Links, jsonLink{Label: lk.Label, URL: lk.URL})
			}
		}

		entries = append(entries, je)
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
