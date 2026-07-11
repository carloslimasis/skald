package cli

import (
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/carloslimasis/skald/internal/model"
)

// categorySlugs returns the accepted --category values, comma-separated.
func categorySlugs() string {
	cats := model.AllCategories()
	out := make([]string, len(cats))
	for i, c := range cats {
		out[i] = string(c)
	}
	return strings.Join(out, ", ")
}

// TranslateError maps domain errors to user-facing pt-BR messages. Unknown
// errors pass through unchanged.
func TranslateError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, model.ErrEmptyTitle):
		return errors.New("o título é obrigatório: informe --title/-t")
	case errors.Is(err, model.ErrInvalidCategory):
		return fmt.Errorf("categoria inválida: use %s (ou: entrega, impacto, aprendizado, colaboração)", categorySlugs())
	case errors.Is(err, model.ErrNotFound):
		return errors.New("conquista não encontrada: confira o id com 'skald list'")
	default:
		return err
	}
}

// WrapErrors decorates every RunE in the command tree so domain errors are
// translated to pt-BR before being rendered to the user.
func WrapErrors(cmd *cobra.Command) {
	if run := cmd.RunE; run != nil {
		cmd.RunE = func(c *cobra.Command, args []string) error {
			return TranslateError(run(c, args))
		}
	}
	for _, sub := range cmd.Commands() {
		WrapErrors(sub)
	}
}

// Localize translates cobra's built-in commands and flags (completion, help,
// --help/--version) to pt-BR, keeping the whole terminal surface consistent.
func Localize(root *cobra.Command) {
	root.InitDefaultHelpCmd()
	root.InitDefaultCompletionCmd()
	for _, c := range root.Commands() {
		switch c.Name() {
		case "help":
			c.Short = "Ajuda sobre qualquer comando"
		case "completion":
			c.Short = "Gera o script de autocompletar para o seu shell"
			for _, sc := range c.Commands() {
				sc.Short = "Gera o script de autocompletar para " + sc.Name()
			}
		}
	}
	localizeFlags(root)
}

func localizeFlags(c *cobra.Command) {
	c.InitDefaultHelpFlag()
	if f := c.Flags().Lookup("help"); f != nil {
		f.Usage = "ajuda para " + c.Name()
	}
	if c.Version != "" {
		c.InitDefaultVersionFlag()
		if f := c.Flags().Lookup("version"); f != nil {
			f.Usage = "versão do " + c.Name()
		}
	}
	for _, sub := range c.Commands() {
		localizeFlags(sub)
	}
}
