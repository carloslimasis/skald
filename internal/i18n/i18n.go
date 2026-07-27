// Package i18n localizes every string skald shows to a user.
//
// Messages live in embedded TOML catalogs (locales/*.toml) and are resolved
// through a Printer. Most call sites use the package-level helpers, which are
// backed by a default Printer set once at startup from the environment; the
// export engine takes an explicit Printer so a document can be rendered in a
// different language than the interface.
package i18n

import (
	"embed"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/BurntSushi/toml"
	goi18n "github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/language"
)

//go:embed locales/*.toml
var localesFS embed.FS

// Supported lists the languages skald ships with, in display order. The first
// entry is the fallback used when detection fails or a language is unknown.
var Supported = []language.Tag{
	language.English,
	language.BrazilianPortuguese,
}

// bundle holds every parsed catalog; built once, safe for concurrent reads.
var (
	bundleOnce sync.Once
	bundle     *goi18n.Bundle
)

func catalog() *goi18n.Bundle {
	bundleOnce.Do(func() {
		b := goi18n.NewBundle(Supported[0])
		b.RegisterUnmarshalFunc("toml", toml.Unmarshal)
		entries, err := localesFS.ReadDir("locales")
		if err != nil {
			return
		}
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".toml") {
				continue
			}
			// Parse failures would mean a broken build artifact; there is no
			// sensible recovery beyond falling back to the message IDs.
			_, _ = b.LoadMessageFileFS(localesFS, filepath.Join("locales", e.Name()))
		}
		bundle = b
	})
	return bundle
}

// Printer renders messages for one language.
type Printer struct {
	tag       language.Tag
	localizer *goi18n.Localizer
}

// New builds a Printer for the given tag, falling back to the default language
// for anything the catalogs don't cover.
func New(tag language.Tag) *Printer {
	return &Printer{
		tag:       tag,
		localizer: goi18n.NewLocalizer(catalog(), tag.String(), Supported[0].String()),
	}
}

// Tag reports the language this Printer renders.
func (p *Printer) Tag() language.Tag { return p.tag }

// T renders the message with the given id. Optional template data fills the
// {{.Placeholders}} in the message. A missing message degrades to its id
// rather than panicking, so a translation gap never breaks the program.
func (p *Printer) T(id string, data ...map[string]any) string {
	cfg := &goi18n.LocalizeConfig{MessageID: id}
	if len(data) > 0 {
		cfg.TemplateData = data[0]
	}
	s, err := p.localizer.Localize(cfg)
	if err != nil {
		return id
	}
	return s
}

// N renders a pluralized message, choosing the form for count. The count is
// also exposed to the template as {{.Count}}.
func (p *Printer) N(id string, count int, data ...map[string]any) string {
	td := map[string]any{"Count": count}
	if len(data) > 0 {
		for k, v := range data[0] {
			td[k] = v
		}
	}
	s, err := p.localizer.Localize(&goi18n.LocalizeConfig{
		MessageID:    id,
		PluralCount:  count,
		TemplateData: td,
	})
	if err != nil {
		return id
	}
	return s
}

// The package-level default Printer, used by the CLI and TUI.
var (
	mu      sync.RWMutex
	current = New(Supported[0])
)

// SetDefault installs the Printer used by the package-level helpers.
func SetDefault(p *Printer) {
	mu.Lock()
	current = p
	mu.Unlock()
}

// Default returns the active Printer.
func Default() *Printer {
	mu.RLock()
	defer mu.RUnlock()
	return current
}

// T localizes through the default Printer.
func T(id string, data ...map[string]any) string { return Default().T(id, data...) }

// N pluralizes through the default Printer.
func N(id string, count int, data ...map[string]any) string {
	return Default().N(id, count, data...)
}

// Tag reports the default Printer's language.
func Tag() language.Tag { return Default().Tag() }

// Parse resolves a user-supplied language name ("pt-BR", "pt_BR.UTF-8", "en")
// to a supported tag. It reports whether the language was recognized; on
// failure the fallback language is returned.
func Parse(s string) (language.Tag, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return Supported[0], false
	}
	// Locale environment values look like "pt_BR.UTF-8@modifier".
	s = strings.SplitN(s, "@", 2)[0]
	s = strings.SplitN(s, ".", 2)[0]
	s = strings.ReplaceAll(s, "_", "-")

	tag, err := language.Parse(s)
	if err != nil {
		return Supported[0], false
	}
	matcher := language.NewMatcher(Supported)
	_, idx, conf := matcher.Match(tag)
	if conf == language.No {
		return Supported[0], false
	}
	return Supported[idx], true
}

// Detect resolves the language from the environment, honoring LANGUAGE, LC_ALL,
// LC_MESSAGES and LANG in the order the C locale conventions define. Unset or
// unrecognized values yield the fallback language.
func Detect() language.Tag {
	for _, env := range []string{"LANGUAGE", "LC_ALL", "LC_MESSAGES", "LANG"} {
		v := os.Getenv(env)
		if v == "" || v == "C" || v == "POSIX" {
			continue
		}
		// LANGUAGE may hold a colon-separated priority list.
		for _, candidate := range strings.Split(v, ":") {
			if tag, ok := Parse(candidate); ok {
				return tag
			}
		}
	}
	return Supported[0]
}

// Names maps each supported language to its endonym, for help text.
func Names() []string {
	out := make([]string, len(Supported))
	for i, t := range Supported {
		out[i] = t.String()
	}
	return out
}

// MonthName returns the localized abbreviated month name (1 = January). The
// catalog holds all twelve as one comma-separated message so translators edit
// a single entry.
func MonthName(p *Printer, m time.Month) string {
	if p == nil {
		p = Default()
	}
	parts := strings.Split(p.T("date.monthsShort"), ",")
	i := int(m) - 1
	if i < 0 || i >= len(parts) {
		return m.String()
	}
	return strings.TrimSpace(parts[i])
}

// MonthNameLong returns the localized full month name (1 = January), for
// prose-like contexts such as the exported document's period headings.
func MonthNameLong(p *Printer, m time.Month) string {
	if p == nil {
		p = Default()
	}
	parts := strings.Split(p.T("date.monthsLong"), ",")
	i := int(m) - 1
	if i < 0 || i >= len(parts) {
		return m.String()
	}
	return strings.TrimSpace(parts[i])
}
