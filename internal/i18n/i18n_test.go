package i18n

import (
	"strings"
	"testing"

	"golang.org/x/text/language"
)

func TestCatalogsResolve(t *testing.T) {
	en := New(language.English)
	pt := New(language.BrazilianPortuguese)

	if got := en.T("cmd.add.short"); got != "Record a new entry" {
		t.Errorf("en cmd.add.short = %q", got)
	}
	if got := pt.T("cmd.add.short"); got != "Registra uma nova conquista" {
		t.Errorf("pt cmd.add.short = %q", got)
	}
	if got := pt.T("msg.entryCreated", map[string]any{"ID": 7, "Title": "X"}); got != "Conquista #7 registrada: X" {
		t.Errorf("pt msg.entryCreated = %q", got)
	}
}

func TestPlurals(t *testing.T) {
	pt := New(language.BrazilianPortuguese)
	en := New(language.English)

	if got := pt.N("tui.count", 1); got != "1 conquista" {
		t.Errorf("pt singular = %q", got)
	}
	if got := pt.N("tui.count", 3); got != "3 conquistas" {
		t.Errorf("pt plural = %q", got)
	}
	if got := en.N("tui.count", 1); got != "1 entry" {
		t.Errorf("en singular = %q", got)
	}
	if got := en.N("tui.count", 0); got != "0 entries" {
		t.Errorf("en zero = %q", got)
	}
	// The noun agrees with the total, not the count: "1 de 4 conquistas".
	if got := pt.N("tui.countFiltered", 1, map[string]any{"Total": 4}); got != "1 de 4 conquistas" {
		t.Errorf("pt countFiltered = %q", got)
	}
}

// A missing id must degrade to the id, never panic or return empty.
func TestMissingMessage(t *testing.T) {
	if got := New(language.English).T("does.not.exist"); got != "does.not.exist" {
		t.Errorf("missing id = %q", got)
	}
}

func TestParse(t *testing.T) {
	tests := map[string]struct {
		want language.Tag
		ok   bool
	}{
		"pt_BR.UTF-8":     {language.BrazilianPortuguese, true},
		"pt-BR":           {language.BrazilianPortuguese, true},
		"pt":              {language.BrazilianPortuguese, true},
		"en_US.UTF-8":     {language.English, true},
		"en":              {language.English, true},
		"klingon":         {language.English, false},
		"":                {language.English, false},
		"de_DE.UTF-8@eur": {language.English, false},
	}
	for in, want := range tests {
		got, ok := Parse(in)
		if ok != want.ok {
			t.Errorf("Parse(%q) ok = %v, want %v", in, ok, want.ok)
			continue
		}
		if want.ok && got != want.want {
			t.Errorf("Parse(%q) = %v, want %v", in, got, want.want)
		}
	}
}

func TestDetect(t *testing.T) {
	for _, env := range []string{"LANGUAGE", "LC_ALL", "LC_MESSAGES", "LANG"} {
		t.Setenv(env, "")
	}
	if got := Detect(); got != language.English {
		t.Errorf("no env: Detect() = %v, want English fallback", got)
	}
	t.Setenv("LANG", "pt_BR.UTF-8")
	if got := Detect(); got != language.BrazilianPortuguese {
		t.Errorf("LANG=pt_BR: Detect() = %v", got)
	}
	// LC_ALL outranks LANG.
	t.Setenv("LC_ALL", "en_US.UTF-8")
	if got := Detect(); got != language.English {
		t.Errorf("LC_ALL should win: Detect() = %v", got)
	}
}

// Every id present in one catalog must exist in the other, so a language
// never silently falls back mid-screen.
func TestCatalogsInSync(t *testing.T) {
	en := New(language.English)
	pt := New(language.BrazilianPortuguese)
	ids := collectIDs(t)
	if len(ids) < 100 {
		t.Fatalf("expected the catalog to be substantial, found %d ids", len(ids))
	}
	for _, id := range ids {
		if strings.HasPrefix(en.T(id), id) && en.T(id) == id {
			t.Errorf("id %q missing from the English catalog", id)
		}
		if pt.T(id) == id {
			t.Errorf("id %q missing from the pt-BR catalog", id)
		}
	}
}
