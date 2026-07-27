package export

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/text/language"

	"github.com/carloslimasis/skald/internal/i18n"
	"github.com/carloslimasis/skald/internal/model"
)

var update = flag.Bool("update", false, "regenerate golden files")

// fixedNow is the deterministic "generated at" instant used across tests so
// golden output does not drift with wall-clock time.
var fixedNow = time.Date(2024, time.December, 31, 12, 0, 0, 0, time.UTC)

func date(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// sampleEntries returns a fixed, deterministic set of entries spanning multiple
// quarters and years, across every category, with tags and links.
func sampleEntries() []model.Entry {
	return []model.Entry{
		{
			ID:          1,
			Title:       "Lançou o serviço de faturamento v2",
			Description: "Reescrita completa com zero downtime.",
			OccurredAt:  date(2024, time.March, 12),
			Category:    model.CategoryDelivery,
			Impact:      "Reduziu erros de cobrança em 40%",
			Project:     "Billing",
			Tags:        []model.Tag{{ID: 1, Name: "go"}, {ID: 2, Name: "postgres"}},
			Links: []model.Link{
				{ID: 1, Label: "PR #42", URL: "https://example.com/pr/42"},
				{ID: 2, Label: "Design doc", URL: "https://example.com/doc"},
			},
		},
		{
			ID:         2,
			Title:      "Reduziu p99 de latência da API",
			OccurredAt: date(2024, time.February, 3),
			Category:   model.CategoryImpact,
			Impact:     "De 800ms para 120ms",
			Project:    "Platform",
			Tags:       []model.Tag{{ID: 3, Name: "performance"}},
		},
		{
			ID:         3,
			Title:      "Concluiu curso avançado de Kubernetes",
			OccurredAt: date(2024, time.January, 20),
			Category:   model.CategoryLearning,
			Tags:       []model.Tag{{ID: 4, Name: "k8s"}, {ID: 5, Name: "devops"}},
		},
		{
			ID:         4,
			Title:      "Mentorou dois desenvolvedores juniores",
			OccurredAt: date(2024, time.May, 8),
			Category:   model.CategoryCollaboration,
			Impact:     "Ambos promovidos no ciclo seguinte",
			Project:    "Team",
		},
		{
			ID:         5,
			Title:      "Migrou pipeline de CI para GitHub Actions",
			OccurredAt: date(2024, time.June, 15),
			Category:   model.CategoryDelivery,
			Project:    "Infra",
			Links: []model.Link{
				{ID: 3, Label: "Runbook", URL: "https://example.com/runbook"},
			},
		},
		{
			ID:         6,
			Title:      "Publicou artigo técnico interno",
			OccurredAt: date(2023, time.November, 2),
			Category:   model.CategoryLearning,
			Impact:     "1.2k visualizações",
		},
	}
}

// withFixedClock runs fn with timeNow pinned to fixedNow.
func withFixedClock(t *testing.T, fn func()) {
	t.Helper()
	prev := timeNow
	timeNow = func() time.Time { return fixedNow }
	defer func() { timeNow = prev }()
	fn()
}

func goldenPath(name string) string {
	return filepath.Join("testdata", name+".golden.md")
}

// assertGolden compares got against the committed golden file, regenerating it
// when -update is passed.
func assertGolden(t *testing.T, name, got string) {
	t.Helper()
	path := goldenPath(name)
	if *update {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("mkdir testdata: %v", err)
		}
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatalf("write golden %s: %v", path, err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read golden %s: %v (run tests with -update to create it)", path, err)
	}
	if got != string(want) {
		t.Errorf("output mismatch for %s.\n--- got ---\n%s\n--- want ---\n%s", name, got, string(want))
	}
}

func TestRenderMarkdownGolden(t *testing.T) {
	cases := []struct {
		name string
		opts Options
	}{
		{"quarter", Options{Title: "Minhas Conquistas", GroupBy: GroupByQuarter, Printer: ptPrinter()}},
		{"month", Options{Title: "Minhas Conquistas", GroupBy: GroupByMonth, Printer: ptPrinter()}},
		{"year", Options{Title: "Minhas Conquistas", GroupBy: GroupByYear, Printer: ptPrinter()}},
		{"none", Options{Title: "Minhas Conquistas", GroupBy: GroupByNone, Printer: ptPrinter()}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var got string
			withFixedClock(t, func() {
				out, err := RenderMarkdown(sampleEntries(), tc.opts)
				if err != nil {
					t.Fatalf("RenderMarkdown: %v", err)
				}
				got = out
			})
			assertGolden(t, tc.name, got)
		})
	}
}

func TestRenderMarkdownEmpty(t *testing.T) {
	var got string
	withFixedClock(t, func() {
		opts := DefaultOptions()
		opts.Printer = ptPrinter()
		out, err := RenderMarkdown(nil, opts)
		if err != nil {
			t.Fatalf("RenderMarkdown: %v", err)
		}
		got = out
	})
	assertGolden(t, "empty", got)
	if !strings.Contains(got, "Nenhuma conquista") {
		t.Errorf("empty document should contain a no-entries note, got:\n%s", got)
	}
}

// ptPrinter pins rendering to pt-BR so golden files stay stable regardless of
// the environment's locale.
func ptPrinter() *i18n.Printer { return i18n.New(language.BrazilianPortuguese) }

func TestDefaultOptions(t *testing.T) {
	opts := DefaultOptions()
	if opts.GroupBy != GroupByQuarter {
		t.Errorf("default GroupBy = %q, want %q", opts.GroupBy, GroupByQuarter)
	}
	// The title is deliberately empty: RenderMarkdown fills it from the
	// document's catalog, so --lang also translates the heading.
	if opts.Title != "" {
		t.Errorf("default Title should be empty, got %q", opts.Title)
	}
	if got := mustRender(t, nil, opts); !strings.Contains(got, "Achievements Document") {
		t.Errorf("rendered default title missing, got:\n%s", got)
	}
}

func TestRenderDefaultsGroupBy(t *testing.T) {
	// An empty GroupBy should fall back to quarter and still render.
	withFixedClock(t, func() {
		out, err := RenderMarkdown(sampleEntries(), Options{Title: "X", Printer: ptPrinter()})
		if err != nil {
			t.Fatalf("RenderMarkdown: %v", err)
		}
		if !strings.Contains(out, "Trimestre") {
			t.Errorf("expected quarterly grouping in output, got:\n%s", out)
		}
	})
}

// mustRender renders or fails the test.
func mustRender(t *testing.T, entries []model.Entry, opts Options) string {
	t.Helper()
	out, err := RenderMarkdown(entries, opts)
	if err != nil {
		t.Fatalf("RenderMarkdown: %v", err)
	}
	return out
}

// TestRenderLanguage proves a document can be written in a language other than
// the interface's: same entries, two languages, different headings.
func TestRenderLanguage(t *testing.T) {
	withFixedClock(t, func() {
		en := mustRender(t, sampleEntries(), Options{GroupBy: GroupByQuarter, Printer: i18n.New(language.English)})
		pt := mustRender(t, sampleEntries(), Options{GroupBy: GroupByQuarter, Printer: ptPrinter()})

		for _, want := range []string{"Achievements Document", "Q2 2024", "Delivery & Projects", "**Impact:**"} {
			if !strings.Contains(en, want) {
				t.Errorf("English document missing %q:\n%s", want, en)
			}
		}
		for _, want := range []string{"Documento de Conquistas", "2º Trimestre de 2024", "Entregas & Projetos", "**Impacto:**"} {
			if !strings.Contains(pt, want) {
				t.Errorf("pt-BR document missing %q:\n%s", want, pt)
			}
		}
	})
}

func TestRenderInvalidGroupBy(t *testing.T) {
	_, err := RenderMarkdown(sampleEntries(), Options{GroupBy: GroupMode("weekly")})
	if err == nil {
		t.Fatal("expected error for invalid group mode")
	}
}

func TestRenderTitleFallback(t *testing.T) {
	withFixedClock(t, func() {
		out, err := RenderMarkdown(nil, Options{Title: "   ", GroupBy: GroupByNone, Printer: ptPrinter()})
		if err != nil {
			t.Fatalf("RenderMarkdown: %v", err)
		}
		if !strings.Contains(out, "# "+DefaultOptions().Title) {
			t.Errorf("blank title should fall back to default, got:\n%s", out)
		}
	})
}

func TestTemplateOverride(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "custom.tmpl")
	custom := "CUSTOM {{ .Title }} :: {{ .Total }}\n"
	if err := os.WriteFile(path, []byte(custom), 0o644); err != nil {
		t.Fatalf("write custom template: %v", err)
	}
	withFixedClock(t, func() {
		out, err := RenderMarkdown(sampleEntries(), Options{
			Title:        "Override",
			GroupBy:      GroupByNone,
			TemplatePath: path,
		})
		if err != nil {
			t.Fatalf("RenderMarkdown: %v", err)
		}
		want := "CUSTOM Override :: 6\n"
		if out != want {
			t.Errorf("override output = %q, want %q", out, want)
		}
	})
}

func TestTemplateOverrideMissingFile(t *testing.T) {
	_, err := RenderMarkdown(sampleEntries(), Options{
		GroupBy:      GroupByNone,
		TemplatePath: filepath.Join(t.TempDir(), "does-not-exist.tmpl"),
	})
	if err == nil {
		t.Fatal("expected error for missing template file")
	}
}

func TestGroupingCategoryOrder(t *testing.T) {
	// Within a single-group (none) render, categories must appear in
	// AllCategories order: delivery, impact, learning, collaboration.
	withFixedClock(t, func() {
		out, err := RenderMarkdown(sampleEntries(), Options{Title: "X", GroupBy: GroupByNone})
		if err != nil {
			t.Fatalf("RenderMarkdown: %v", err)
		}
		order := []string{
			model.CategoryDelivery.Label(),
			model.CategoryImpact.Label(),
			model.CategoryLearning.Label(),
			model.CategoryCollaboration.Label(),
		}
		last := -1
		for _, label := range order {
			idx := strings.Index(out, "### "+label)
			if idx < 0 {
				t.Fatalf("missing category heading %q", label)
			}
			if idx < last {
				t.Errorf("category %q out of order", label)
			}
			last = idx
		}
	})
}

func TestGroupingDateDescWithinCategory(t *testing.T) {
	// Two delivery entries exist: March 12 and June 15. Under GroupByNone they
	// share a category bucket and June must precede March (date desc).
	withFixedClock(t, func() {
		out, err := RenderMarkdown(sampleEntries(), Options{Title: "X", GroupBy: GroupByNone})
		if err != nil {
			t.Fatalf("RenderMarkdown: %v", err)
		}
		june := strings.Index(out, "Migrou pipeline")
		march := strings.Index(out, "Lançou o serviço")
		if june < 0 || march < 0 {
			t.Fatalf("expected both delivery entries present")
		}
		if june > march {
			t.Errorf("entries not sorted date desc: june idx %d should precede march idx %d", june, march)
		}
	})
}

func TestPreview(t *testing.T) {
	md, err := RenderMarkdown(sampleEntries(), DefaultOptions())
	if err != nil {
		t.Fatalf("RenderMarkdown: %v", err)
	}
	out, err := Preview(md, 80)
	if err != nil {
		t.Fatalf("Preview: %v", err)
	}
	if strings.TrimSpace(out) == "" {
		t.Error("preview output should not be empty")
	}
	// A zero/negative width must not error (falls back to a default).
	if _, err := Preview(md, 0); err != nil {
		t.Errorf("Preview with width 0: %v", err)
	}
}
