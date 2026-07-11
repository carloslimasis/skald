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

// translatedError carries a pt-BR message while still unwrapping to the
// domain sentinel, so errors.Is keeps working for callers and tests.
type translatedError struct {
	cause error
	msg   string
}

func (e *translatedError) Error() string { return e.msg }
func (e *translatedError) Unwrap() error { return e.cause }

// TranslateError maps domain errors to user-facing pt-BR messages. Unknown
// errors pass through unchanged; translated errors keep unwrapping to the
// original sentinel.
func TranslateError(err error) error {
	translate := func(msg string) error { return &translatedError{cause: err, msg: msg} }
	switch {
	case err == nil:
		return nil
	case errors.Is(err, model.ErrEmptyTitle):
		return translate("o título é obrigatório: informe --title/-t")
	case errors.Is(err, model.ErrInvalidCategory):
		return translate(fmt.Sprintf("categoria inválida: use %s (confira com 'skald category list')", categorySlugs()))
	case errors.Is(err, model.ErrNotFound):
		return translate("conquista não encontrada: confira o id com 'skald list'")
	case errors.Is(err, model.ErrCategoryExists):
		return translate("já existe uma categoria com esse slug ou alias")
	case errors.Is(err, model.ErrCategoryNotFound):
		return translate("categoria não encontrada: confira com 'skald category list'")
	case errors.Is(err, model.ErrCategoryInUse):
		return translate("a categoria tem conquistas: use --reassign <categoria> para movê-las antes de remover")
	case errors.Is(err, model.ErrCategoryLimit):
		return translate(fmt.Sprintf("limite de %d categorias atingido (as teclas 1-9 da TUI)", model.MaxCategories))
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
