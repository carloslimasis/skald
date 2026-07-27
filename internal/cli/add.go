package cli

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/charmbracelet/huh"
	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/carloslimasis/skald/internal/i18n"
	"github.com/carloslimasis/skald/internal/model"
)

func newAddCmd(repo model.Repository) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "add",
		Short: i18n.T("cmd.add.short"),
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			// With no flags, guide the user through an interactive form
			// instead of failing on the missing required fields.
			if cmd.Flags().NFlag() == 0 {
				if !term.IsTerminal(int(os.Stdin.Fd())) {
					return errors.New(i18n.T("err.noInput"))
				}
				return runInteractiveAdd(cmd, repo)
			}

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

			fmt.Fprintln(cmd.OutOrStdout(), i18n.T("msg.entryCreated", map[string]any{"ID": e.ID, "Title": e.Title}))
			return nil
		},
	}

	registerEntryFlags(cmd)
	return cmd
}

// runInteractiveAdd collects a new entry through a huh form in the terminal
// and persists it, mirroring the flag-based path.
func runInteractiveAdd(cmd *cobra.Command, repo model.Repository) error {
	var (
		title, desc, impact, project string
		dateStr                      = time.Now().Format(dateLayout)
		category                     = model.CategoryDelivery
		tagsStr, linksStr            string
	)

	catOptions := make([]huh.Option[model.Category], 0, len(model.AllCategories()))
	for _, c := range model.AllCategories() {
		catOptions = append(catOptions, huh.NewOption(c.Label(), c))
	}

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title(i18n.T("form.title")).
				Description(i18n.T("form.titleDesc")).
				Validate(func(s string) error {
					if strings.TrimSpace(s) == "" {
						return errors.New(i18n.T("form.titleRequired"))
					}
					return nil
				}).
				Value(&title),
			huh.NewSelect[model.Category]().
				Title(i18n.T("form.category")).
				Options(catOptions...).
				Value(&category),
			huh.NewInput().
				Title(i18n.T("form.date")).
				Description(i18n.T("form.dateDesc")).
				Validate(func(s string) error {
					_, err := parseDate(s)
					return err
				}).
				Value(&dateStr),
		),
		huh.NewGroup(
			huh.NewText().
				Title(i18n.T("form.description")).
				Description(i18n.T("form.descriptionDesc")).
				Value(&desc),
			huh.NewInput().
				Title(i18n.T("form.impact")).
				Description(i18n.T("form.impactDesc")).
				Value(&impact),
			huh.NewInput().
				Title(i18n.T("form.project")).
				Description(i18n.T("form.projectDesc")).
				Value(&project),
		),
		huh.NewGroup(
			huh.NewInput().
				Title(i18n.T("form.tags")).
				Description(i18n.T("form.tagsDesc")).
				Value(&tagsStr),
			huh.NewText().
				Title(i18n.T("form.links")).
				Description(i18n.T("form.linksDesc")).
				Value(&linksStr),
		),
	)

	if err := form.Run(); err != nil {
		if errors.Is(err, huh.ErrUserAborted) {
			fmt.Fprintln(cmd.OutOrStdout(), i18n.T("msg.cancelled"))
			return nil
		}
		return err
	}

	occurredAt, err := parseDate(dateStr)
	if err != nil {
		return err
	}

	var rawLinks []string
	for _, line := range strings.Split(linksStr, "\n") {
		if strings.TrimSpace(line) != "" {
			rawLinks = append(rawLinks, line)
		}
	}
	links, err := linksFromFlags(rawLinks)
	if err != nil {
		return err
	}

	e := &model.Entry{
		Title:       strings.TrimSpace(title),
		Description: desc,
		OccurredAt:  occurredAt,
		Category:    category,
		Impact:      impact,
		Project:     project,
		Tags:        tagsFromNames(strings.Split(tagsStr, ",")),
		Links:       links,
	}
	if err := e.Validate(); err != nil {
		return err
	}
	if err := repo.Create(cmd.Context(), e); err != nil {
		return err
	}
	fmt.Fprintln(cmd.OutOrStdout(), i18n.T("msg.entryCreated", map[string]any{"ID": e.ID, "Title": e.Title}))
	return nil
}
