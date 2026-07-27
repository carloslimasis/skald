package cli

import (
	"os"
	"testing"

	"golang.org/x/text/language"

	"github.com/carloslimasis/skald/internal/i18n"
)

// TestMain pins the language for the whole package. Assertions in these tests
// spell out pt-BR strings, and without pinning they would follow whatever
// locale the developer's (or CI's) environment happens to carry.
func TestMain(m *testing.M) {
	i18n.SetDefault(i18n.New(language.BrazilianPortuguese))
	os.Exit(m.Run())
}
