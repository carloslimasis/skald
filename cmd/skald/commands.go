package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/carloslimasis/skald/internal/config"
	"github.com/carloslimasis/skald/internal/export"
	"github.com/carloslimasis/skald/internal/i18n"
	"github.com/carloslimasis/skald/internal/model"
	"github.com/carloslimasis/skald/internal/tui"
	"github.com/carloslimasis/skald/internal/version"
)

const dateLayout = "2006-01-02"

// newVersionCmd prints full build metadata.
func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: i18n.T("cmd.version.short"),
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
		Short: i18n.T("cmd.tui.short"),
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
		langStr        string
	)

	cmd := &cobra.Command{
		Use:   "export",
		Short: i18n.T("cmd.export.short"),
		Long:  i18n.T("cmd.export.long"),
		Args:  cobra.NoArgs,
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
					return errors.New(i18n.T("err.invalidFrom", map[string]any{"Value": strconv.Quote(fromStr)}))
				}
				filter.From = &t
			}
			if toStr != "" {
				t, err := time.Parse(dateLayout, toStr)
				if err != nil {
					return errors.New(i18n.T("err.invalidTo", map[string]any{"Value": strconv.Quote(toStr)}))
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
			// The document can be written in a different language than the
			// interface — you may read English but hand your manager pt-BR.
			if langStr != "" {
				tag, ok := i18n.Parse(langStr)
				if !ok {
					return errors.New(i18n.T("err.invalidLang", map[string]any{
						"Value":     strconv.Quote(langStr),
						"Languages": strings.Join(i18n.Names(), ", "),
					}))
				}
				opts.Printer = i18n.New(tag)
			}
			if group != "" {
				gm := export.GroupMode(group)
				if !gm.Valid() {
					return errors.New(i18n.T("err.invalidGroup", map[string]any{"Value": strconv.Quote(group)}))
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
			fmt.Fprintln(cmd.ErrOrStderr(), i18n.N("msg.exported", len(entries), map[string]any{"Path": output}))
			return nil
		},
	}

	f := cmd.Flags()
	f.StringVar(&fromStr, "from", "", i18n.T("flag.from"))
	f.StringVar(&toStr, "to", "", i18n.T("flag.to"))
	f.StringArrayVarP(&categories, "category", "c", nil, i18n.T("flag.filterCategory"))
	f.StringArrayVar(&tags, "tag", nil, i18n.T("flag.filterTag"))
	f.StringVarP(&project, "project", "p", "", i18n.T("flag.filterProject"))
	f.StringVarP(&search, "search", "s", "", i18n.T("flag.search"))
	f.StringVarP(&group, "group", "g", "", i18n.T("flag.group"))
	f.StringVar(&title, "title", "", i18n.T("flag.exportTitle"))
	f.StringVar(&templatePath, "template", "", i18n.T("flag.template"))
	f.StringVarP(&output, "output", "o", "", i18n.T("flag.output"))
	f.BoolVar(&preview, "preview", false, i18n.T("flag.preview"))
	f.StringVar(&langStr, "lang", "", i18n.T("flag.exportLang", map[string]any{
		"Languages": strings.Join(i18n.Names(), ", "),
	}))

	return cmd
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
