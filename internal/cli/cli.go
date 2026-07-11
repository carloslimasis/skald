// Package cli builds skald's cobra command tree.
//
// Every command operates through an injected model.Repository; this package
// never imports internal/store, so the CLI can be developed and tested against
// the Repository contract in isolation. Integration wires the real SQLite store
// (and additional commands such as export/tui) onto the tree returned by
// NewRootCmd.
package cli

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/fang"
	"github.com/spf13/cobra"

	"github.com/carloslimasis/skald/internal/model"
)

// dateLayout is the canonical date format accepted and emitted by the CLI.
const dateLayout = "2006-01-02"

// NewRootCmd builds the root `skald` command with all data-only subcommands
// attached. Additional commands (export, tui) may be attached to the returned
// command during integration.
func NewRootCmd(repo model.Repository) *cobra.Command {
	root := &cobra.Command{
		Use:           "skald",
		Short:         "skald — seu brag document na linha de comando",
		Long:          "skald registra e organiza suas conquistas profissionais (brag document) direto do terminal.",
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	root.AddCommand(
		newAddCmd(repo),
		newListCmd(repo),
		newEditCmd(repo),
		newRemoveCmd(repo),
		newSearchCmd(repo),
		newStatsCmd(repo),
		newImportCmd(repo),
		newBackupCmd(repo),
		newCategoryCmd(repo),
	)

	// Translate domain errors on the built-in tree. Idempotent: commands added
	// later are covered by the WrapErrors call at assembly time (Execute/main).
	WrapErrors(root)

	return root
}

// Execute runs the root command through fang, applying its styling.
func Execute(repo model.Repository) {
	root := NewRootCmd(repo)
	WrapErrors(root)
	Localize(root)
	if err := fang.Execute(context.Background(), root); err != nil {
		// fang already renders the error; a non-zero exit is handled by fang.
		_ = err
	}
}

// parseDate parses a date flag, accepting either the canonical YYYY-MM-DD
// layout or a full RFC3339 timestamp.
func parseDate(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if t, err := time.Parse(dateLayout, s); err == nil {
		return t, nil
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t, nil
	}
	return time.Time{}, fmt.Errorf("data inválida %q: use o formato AAAA-MM-DD", s)
}

// parseLink parses a "Label=https://url" flag value into a model.Link. The
// label may contain '=' — only the first '=' separates label from URL.
func parseLink(s string) (model.Link, error) {
	label, url, ok := strings.Cut(s, "=")
	if !ok {
		// No label: treat the whole value as the URL.
		url = strings.TrimSpace(s)
		if url == "" {
			return model.Link{}, fmt.Errorf("link vazio")
		}
		return model.Link{URL: url}, nil
	}
	label = strings.TrimSpace(label)
	url = strings.TrimSpace(url)
	if url == "" {
		return model.Link{}, fmt.Errorf("link %q sem URL: use \"Rótulo=https://url\"", s)
	}
	return model.Link{Label: label, URL: url}, nil
}

// tagsFromNames builds model.Tag values from raw names, trimming blanks.
func tagsFromNames(names []string) []model.Tag {
	tags := make([]model.Tag, 0, len(names))
	for _, n := range names {
		n = strings.TrimSpace(n)
		if n == "" {
			continue
		}
		tags = append(tags, model.Tag{Name: n})
	}
	return tags
}

// linksFromFlags parses repeated --link values into model.Link values.
func linksFromFlags(raw []string) ([]model.Link, error) {
	links := make([]model.Link, 0, len(raw))
	for _, r := range raw {
		if strings.TrimSpace(r) == "" {
			continue
		}
		l, err := parseLink(r)
		if err != nil {
			return nil, err
		}
		links = append(links, l)
	}
	return links, nil
}

// registerEntryFlags registers the shared flag set used by add and edit.
func registerEntryFlags(cmd *cobra.Command) {
	f := cmd.Flags()
	f.StringP("title", "t", "", "título da conquista (obrigatório)")
	f.StringP("desc", "d", "", "descrição em Markdown")
	f.String("date", "", "data no formato AAAA-MM-DD (padrão: hoje)")
	f.StringP("category", "c", "", "categoria (slug ou alias — veja 'skald category list')")
	f.String("impact", "", "resultado mensurável / impacto")
	f.StringP("project", "p", "", "projeto associado")
	f.StringArray("tag", nil, "tag (pode repetir)")
	f.StringArray("link", nil, "link no formato \"Rótulo=https://url\" (pode repetir)")
}
