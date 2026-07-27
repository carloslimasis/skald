package tui

import (
	"os"
	"testing"

	"golang.org/x/text/language"

	"github.com/carloslimasis/skald/internal/i18n"
)

// TestMain pins the language for the whole package: assertions here spell out
// pt-BR strings, which would otherwise follow the developer's locale.
func TestMain(m *testing.M) {
	i18n.SetDefault(i18n.New(language.BrazilianPortuguese))
	os.Exit(m.Run())
}
