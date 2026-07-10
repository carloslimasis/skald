package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	"github.com/carloslimasis/skald/internal/config"
	"github.com/carloslimasis/skald/internal/export"
	"github.com/carloslimasis/skald/internal/model"
	"github.com/carloslimasis/skald/internal/tui"
	"github.com/carloslimasis/skald/internal/version"
)

const dateLayout = "2006-01-02"

// newVersionCmd prints full build metadata.
func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Mostra a versão do skald",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Fprintln(cmd.OutOrStdout(), version.String())
		},
	}
}

// newTUICmd exposes the interactive TUI as an explicit subcommand (bare `skald`
// launches it too).
func newTUICmd(repo model.Repository, exporter tui.MarkdownExporter) *cobra.Command {
	return &cobra.Command{
		Use:   "tui",
		Short: "Abre a interface interativa (TUI)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return tui.Run(repo, exporter)
		},
	}
}

// newExportCmd bridges the store and the export engine: it filters entries and
// renders them to Markdown (or a glamour-styled terminal preview).
func newExportCmd(repo model.Repository, cfg *config.Config) *cobra.Command {
	var (
		fromStr, toStr string
		categories     []string
		tags           []string
		project        string
		search         string
		group          string
		title          string
		templatePath   string
		output         string
		preview        bool
	)

	cmd := &cobra.Command{
		Use:   "export",
		Short: "Exporta o brag document em Markdown",
		Long: "Exporta as conquistas em Markdown, agrupadas por período e categoria.\n" +
			"Aceita os mesmos filtros de listagem e um template customizado.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			filter := model.Filter{Project: project, Query: search, Tags: tags}

			for _, c := range categories {
				cat, err := model.ParseCategory(c)
				if err != nil {
					return err
				}
				filter.Categories = append(filter.Categories, cat)
			}
			if fromStr != "" {
				t, err := time.Parse(dateLayout, fromStr)
				if err != nil {
					return fmt.Errorf("--from inválido %q: use AAAA-MM-DD", fromStr)
				}
				filter.From = &t
			}
			if toStr != "" {
				t, err := time.Parse(dateLayout, toStr)
				if err != nil {
					return fmt.Errorf("--to inválido %q: use AAAA-MM-DD", toStr)
				}
				filter.To = &t
			}

			entries, err := repo.List(cmd.Context(), filter)
			if err != nil {
				return err
			}

			opts := export.DefaultOptions()
			if title != "" {
				opts.Title = title
			}
			if group != "" {
				gm := export.GroupMode(group)
				if !gm.Valid() {
					return fmt.Errorf("--group inválido %q: use month, quarter, year ou none", group)
				}
				opts.GroupBy = gm
			}
			switch {
			case templatePath != "":
				opts.TemplatePath = templatePath
			default:
				// Honor a user template dropped in the config dir, if present.
				if def := filepath.Join(cfg.TemplateDir, "default.md.tmpl"); fileExists(def) {
					opts.TemplatePath = def
				}
			}

			md, err := export.RenderMarkdown(entries, opts)
			if err != nil {
				return err
			}

			if preview {
				out, err := export.Preview(md, 0)
				if err != nil {
					return err
				}
				fmt.Fprint(cmd.OutOrStdout(), out)
				return nil
			}

			if output == "" || output == "-" {
				fmt.Fprint(cmd.OutOrStdout(), md)
				return nil
			}
			if err := os.WriteFile(output, []byte(md), 0o644); err != nil {
				return err
			}
			fmt.Fprintf(cmd.ErrOrStderr(), "Exportadas %d conquista(s) para %s\n", len(entries), output)
			return nil
		},
	}

	f := cmd.Flags()
	f.StringVar(&fromStr, "from", "", "data inicial (AAAA-MM-DD)")
	f.StringVar(&toStr, "to", "", "data final (AAAA-MM-DD)")
	f.StringArrayVarP(&categories, "category", "c", nil, "filtra por categoria (pode repetir)")
	f.StringArrayVar(&tags, "tag", nil, "filtra por tag (pode repetir)")
	f.StringVarP(&project, "project", "p", "", "filtra por projeto")
	f.StringVarP(&search, "search", "s", "", "busca full-text (FTS)")
	f.StringVarP(&group, "group", "g", "", "agrupamento: month, quarter, year, none (padrão: quarter)")
	f.StringVar(&title, "title", "", "título do documento")
	f.StringVar(&templatePath, "template", "", "caminho para um template .tmpl customizado")
	f.StringVarP(&output, "output", "o", "", "arquivo de saída (padrão: stdout)")
	f.BoolVar(&preview, "preview", false, "renderiza no terminal (glamour) em vez de gravar o arquivo")

	return cmd
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
