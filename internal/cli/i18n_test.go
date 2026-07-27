package cli

import (
	"strings"
	"testing"

	"golang.org/x/text/language"

	"github.com/carloslimasis/skald/internal/i18n"
)

// withLanguage runs fn with the interface language temporarily switched.
func withLanguage(t *testing.T, tag language.Tag, fn func()) {
	t.Helper()
	prev := i18n.Default()
	i18n.SetDefault(i18n.New(tag))
	defer i18n.SetDefault(prev)
	fn()
}

// TestCommandsSpeakEnglish proves the CLI surface follows the active language,
// not just the pt-BR default the rest of this package pins.
func TestCommandsSpeakEnglish(t *testing.T) {
	withLanguage(t, language.English, func() {
		repo := newFakeRepo()
		seed(t, repo)

		out, err := runCmd(repo, "list")
		if err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		for _, want := range []string{"TITLE", "CATEGORY", "Delivery & Projects"} {
			if !strings.Contains(out, want) {
				t.Errorf("English list missing %q:\n%s", want, out)
			}
		}

		out, err = runCmd(repo, "stats")
		if err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		for _, want := range []string{"Total entries:", "Current streak:", "By category:"} {
			if !strings.Contains(out, want) {
				t.Errorf("English stats missing %q:\n%s", want, out)
			}
		}

		// Errors follow the language too.
		if _, err := runCmd(newFakeRepo(), "add", "-t", "X", "-c", "nope"); err == nil {
			t.Fatal("expected an invalid-category error")
		} else if !strings.Contains(err.Error(), "invalid category") {
			t.Errorf("English error = %q", err)
		}
	})
}

// TestResolveLanguage covers the --lang pre-scan that runs before cobra parses.
func TestResolveLanguage(t *testing.T) {
	for _, env := range []string{"LANGUAGE", "LC_ALL", "LC_MESSAGES", "LANG"} {
		t.Setenv(env, "")
	}
	tests := []struct {
		args []string
		want language.Tag
	}{
		{[]string{"skald", "list"}, language.English},
		{[]string{"skald", "--lang", "pt-BR", "list"}, language.BrazilianPortuguese},
		{[]string{"skald", "--lang=pt_BR.UTF-8", "list"}, language.BrazilianPortuguese},
		{[]string{"skald", "--lang", "klingon"}, language.English},
		{[]string{"skald", "--lang"}, language.English}, // dangling value
	}
	for _, tt := range tests {
		if got := ResolveLanguage(tt.args); got != tt.want {
			t.Errorf("ResolveLanguage(%v) = %v, want %v", tt.args, got, tt.want)
		}
	}

	// With no flag, the environment decides.
	t.Setenv("LANG", "pt_BR.UTF-8")
	if got := ResolveLanguage([]string{"skald", "list"}); got != language.BrazilianPortuguese {
		t.Errorf("env-driven ResolveLanguage = %v", got)
	}
}
