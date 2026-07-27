// Command skald is a brag-document CLI and TUI.
//
// It wires the foundation together: config resolves the on-disk paths, the
// SQLite store implements the repository, and the CLI/TUI/export layers are
// composed onto a single cobra command tree executed through fang. Running
// skald with no subcommand opens the interactive TUI.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/charmbracelet/fang"

	"github.com/carloslimasis/skald/internal/cli"
	"github.com/carloslimasis/skald/internal/config"
	"github.com/carloslimasis/skald/internal/export"
	"github.com/carloslimasis/skald/internal/i18n"
	"github.com/carloslimasis/skald/internal/model"
	"github.com/carloslimasis/skald/internal/store"
	"github.com/carloslimasis/skald/internal/tui"
	"github.com/carloslimasis/skald/internal/version"
)

func main() {
	// fang renders the error itself; main only sets the exit code, so failures
	// aren't reported twice.
	if err := run(); err != nil {
		os.Exit(1)
	}
}

func run() error {
	// Resolve the language before anything builds user-facing strings: command
	// help and flag usage are localized at construction time.
	i18n.SetDefault(i18n.New(cli.ResolveLanguage(os.Args)))

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, i18n.T("err.pathResolve"), err)
		return err
	}

	// Open the database lazily so commands that never touch storage (completion,
	// version, help) don't create or lock it.
	repo := newLazyRepo(func() (model.Repository, error) {
		r, err := store.Open(cfg.DatabasePath)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", i18n.T("err.dbOpen"), err)
		}
		return r, nil
	})
	defer repo.Close()

	// Categories are user-managed: the model registry loads the persisted set
	// on first category lookup, which opens the database only for commands
	// that actually deal with categories.
	model.SetCategoryLoader(func() ([]model.CategoryInfo, error) {
		return repo.Categories(context.Background())
	})

	// exporter bridges the export engine into the TUI's preview view.
	var exporter tui.MarkdownExporter = func(entries []model.Entry) (string, error) {
		return export.RenderMarkdown(entries, export.DefaultOptions())
	}

	root := cli.NewRootCmd(repo)
	cli.RegisterLangFlag(root)
	root.Version = version.Version
	root.AddCommand(
		newTUICmd(repo, exporter),
		newExportCmd(repo, cfg),
		newVersionCmd(),
	)

	// Bare `skald` (no subcommand) opens the interactive TUI.
	root.RunE = func(cmd *cobra.Command, args []string) error {
		return tui.Run(repo, exporter)
	}

	cli.WrapErrors(root)
	cli.Localize(root)

	return fang.Execute(context.Background(), root)
}
