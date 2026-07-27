package cli

import (
	"errors"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/text/language"

	"github.com/carloslimasis/skald/internal/i18n"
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
		return translate(i18n.T("err.emptyTitle"))
	case errors.Is(err, model.ErrInvalidCategory):
		return translate(i18n.T("err.invalidCategory", map[string]any{"Slugs": categorySlugs()}))
	case errors.Is(err, model.ErrNotFound):
		return translate(i18n.T("err.notFound"))
	case errors.Is(err, model.ErrCategoryExists):
		return translate(i18n.T("err.categoryExists"))
	case errors.Is(err, model.ErrCategoryNotFound):
		return translate(i18n.T("err.categoryNotFound"))
	case errors.Is(err, model.ErrCategoryInUse):
		return translate(i18n.T("err.categoryInUse"))
	case errors.Is(err, model.ErrCategoryLimit):
		return translate(i18n.T("err.categoryLimit", map[string]any{"Max": model.MaxCategories}))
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
// --help/--version), keeping the whole terminal surface in one language.
func Localize(root *cobra.Command) {
	root.InitDefaultHelpCmd()
	root.InitDefaultCompletionCmd()
	for _, c := range root.Commands() {
		switch c.Name() {
		case "help":
			c.Short = i18n.T("cmd.help.short")
		case "completion":
			c.Short = i18n.T("cmd.completion.short")
			for _, sc := range c.Commands() {
				sc.Short = i18n.T("cmd.completion.shell", map[string]any{"Shell": sc.Name()})
			}
		}
	}
	localizeFlags(root)
}

func localizeFlags(c *cobra.Command) {
	c.InitDefaultHelpFlag()
	if f := c.Flags().Lookup("help"); f != nil {
		f.Usage = i18n.T("flag.help", map[string]any{"Command": c.Name()})
	}
	if c.Version != "" {
		c.InitDefaultVersionFlag()
		if f := c.Flags().Lookup("version"); f != nil {
			f.Usage = i18n.T("flag.version", map[string]any{"Command": c.Name()})
		}
	}
	for _, sub := range c.Commands() {
		localizeFlags(sub)
	}
}

// LangFlag is the persistent flag that overrides the detected language.
const LangFlag = "lang"

// ResolveLanguage decides which language the process runs in. Cobra cannot help
// here: flag usage strings are localized while the command tree is built, which
// happens before parsing — so the value is pre-scanned straight from argv.
// An unrecognized value falls back to the default language.
func ResolveLanguage(args []string) language.Tag {
	if v := prescanFlag(args, LangFlag); v != "" {
		if tag, ok := i18n.Parse(v); ok {
			return tag
		}
		return i18n.Supported[0]
	}
	return i18n.Detect()
}

// prescanFlag finds "--name value" or "--name=value" in argv.
func prescanFlag(args []string, name string) string {
	for i, a := range args {
		switch {
		case a == "--"+name:
			if i+1 < len(args) {
				return args[i+1]
			}
		case strings.HasPrefix(a, "--"+name+"="):
			return strings.TrimPrefix(a, "--"+name+"=")
		}
	}
	return ""
}

// RegisterLangFlag declares --lang on the root command so it shows up in help
// and is not rejected as unknown. Its value is consumed by ResolveLanguage.
func RegisterLangFlag(root *cobra.Command) {
	root.PersistentFlags().String(LangFlag, "",
		i18n.T("flag.lang", map[string]any{"Languages": strings.Join(i18n.Names(), ", ")}))
}
