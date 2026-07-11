package cli

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/carloslimasis/skald/internal/model"
)

func TestAddParsesDateTagsAndLinks(t *testing.T) {
	repo := newFakeRepo()
	out, err := runCmd(repo,
		"add",
		"--title", "Lançou o serviço X",
		"--desc", "Migração completa",
		"--date", "2025-03-15",
		"--category", "delivery",
		"--impact", "reduziu latência 30%",
		"--project", "Apollo",
		"--tag", "go", "--tag", "backend",
		"--link", "PR=https://github.com/x/y/pull/1",
		"--link", "https://example.com",
	)
	if err != nil {
		t.Fatalf("add failed: %v (out=%q)", err, out)
	}
	if len(repo.entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(repo.entries))
	}

	e := repo.entries[1]
	if e.Title != "Lançou o serviço X" {
		t.Errorf("title = %q", e.Title)
	}
	if got := e.OccurredAt.Format("2006-01-02"); got != "2025-03-15" {
		t.Errorf("date = %q, want 2025-03-15", got)
	}
	if e.Category != model.CategoryDelivery {
		t.Errorf("category = %q", e.Category)
	}
	if e.Project != "Apollo" || e.Impact != "reduziu latência 30%" {
		t.Errorf("project/impact wrong: %q / %q", e.Project, e.Impact)
	}
	if got := e.TagNames(); len(got) != 2 || got[0] != "go" || got[1] != "backend" {
		t.Errorf("tags = %v", got)
	}
	if len(e.Links) != 2 {
		t.Fatalf("links = %v", e.Links)
	}
	if e.Links[0].Label != "PR" || e.Links[0].URL != "https://github.com/x/y/pull/1" {
		t.Errorf("link0 = %+v", e.Links[0])
	}
	if e.Links[1].Label != "" || e.Links[1].URL != "https://example.com" {
		t.Errorf("link1 = %+v", e.Links[1])
	}
}

func TestAddDefaultsDateToToday(t *testing.T) {
	repo := newFakeRepo()
	if _, err := runCmd(repo, "add", "-t", "Sem data", "-c", "impact"); err != nil {
		t.Fatalf("add failed: %v", err)
	}
	e := repo.entries[1]
	if d := time.Since(e.OccurredAt); d < 0 || d > time.Hour {
		t.Errorf("default date not near now: %v", e.OccurredAt)
	}
}

func TestAddEmptyTitleFails(t *testing.T) {
	repo := newFakeRepo()
	_, err := runCmd(repo, "add", "--category", "delivery")
	if !errors.Is(err, model.ErrEmptyTitle) {
		t.Fatalf("want ErrEmptyTitle, got %v", err)
	}
	if len(repo.entries) != 0 {
		t.Errorf("entry should not have been created")
	}
}

func TestAddBadCategoryFails(t *testing.T) {
	repo := newFakeRepo()
	_, err := runCmd(repo, "add", "--title", "X", "--category", "nope")
	if !errors.Is(err, model.ErrInvalidCategory) {
		t.Fatalf("want ErrInvalidCategory, got %v", err)
	}
}

func TestAddBadDateFails(t *testing.T) {
	repo := newFakeRepo()
	_, err := runCmd(repo, "add", "--title", "X", "--category", "delivery", "--date", "15/03/2025")
	if err == nil {
		t.Fatal("expected error for bad date")
	}
}

func TestAddBadLinkFails(t *testing.T) {
	repo := newFakeRepo()
	_, err := runCmd(repo, "add", "--title", "X", "--category", "delivery", "--link", "Label=")
	if err == nil {
		t.Fatal("expected error for link without URL")
	}
}

func seed(t *testing.T, repo *fakeRepo) {
	t.Helper()
	mk := func(title, cat, project, date string, tags ...string) {
		d, _ := time.Parse("2006-01-02", date)
		e := &model.Entry{
			Title:      title,
			Category:   model.Category(cat),
			Project:    project,
			OccurredAt: d,
			Tags:       tagsFromNames(tags),
		}
		if err := repo.Create(context.Background(), e); err != nil {
			t.Fatal(err)
		}
	}
	mk("Deploy inicial", "delivery", "Apollo", "2025-01-10", "go")
	mk("Métrica de retenção", "impact", "Apollo", "2025-02-20", "growth")
	mk("Curso de Rust", "learning", "Pessoal", "2025-03-05", "rust")
}

func TestListRendersTable(t *testing.T) {
	repo := newFakeRepo()
	seed(t, repo)

	out, err := runCmd(repo, "list")
	if err != nil {
		t.Fatalf("list failed: %v", err)
	}
	for _, want := range []string{"Deploy inicial", "Métrica de retenção", "Curso de Rust", "TÍTULO"} {
		if !strings.Contains(out, want) {
			t.Errorf("table missing %q\n%s", want, out)
		}
	}
}

func TestListFilterByCategory(t *testing.T) {
	repo := newFakeRepo()
	seed(t, repo)

	out, err := runCmd(repo, "list", "--category", "delivery")
	if err != nil {
		t.Fatalf("list failed: %v", err)
	}
	if !strings.Contains(out, "Deploy inicial") {
		t.Errorf("expected delivery entry\n%s", out)
	}
	if strings.Contains(out, "Curso de Rust") {
		t.Errorf("learning entry should be filtered out\n%s", out)
	}
}

func TestListFilterByProjectAndTag(t *testing.T) {
	repo := newFakeRepo()
	seed(t, repo)

	out, _ := runCmd(repo, "list", "--project", "Apollo", "--tag", "growth")
	if !strings.Contains(out, "Métrica de retenção") {
		t.Errorf("expected growth entry\n%s", out)
	}
	if strings.Contains(out, "Deploy inicial") {
		t.Errorf("go-tagged entry should be filtered out\n%s", out)
	}
}

func TestListFilterByDateRange(t *testing.T) {
	repo := newFakeRepo()
	seed(t, repo)

	out, _ := runCmd(repo, "list", "--from", "2025-02-01", "--to", "2025-02-28")
	if !strings.Contains(out, "Métrica de retenção") {
		t.Errorf("expected Feb entry\n%s", out)
	}
	if strings.Contains(out, "Deploy inicial") || strings.Contains(out, "Curso de Rust") {
		t.Errorf("out-of-range entries present\n%s", out)
	}
}

func TestListLimit(t *testing.T) {
	repo := newFakeRepo()
	seed(t, repo)

	out, _ := runCmd(repo, "list", "--limit", "1")
	// Newest first => Curso de Rust (March).
	if !strings.Contains(out, "Curso de Rust") {
		t.Errorf("expected newest entry\n%s", out)
	}
	if strings.Contains(out, "Deploy inicial") {
		t.Errorf("limit not applied\n%s", out)
	}
}

func TestListJSON(t *testing.T) {
	repo := newFakeRepo()
	seed(t, repo)

	out, err := runCmd(repo, "list", "--json")
	if err != nil {
		t.Fatalf("list --json failed: %v", err)
	}
	var got []jsonEntry
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, out)
	}
	if len(got) != 3 {
		t.Fatalf("want 3 entries, got %d", len(got))
	}
}

func TestListEmpty(t *testing.T) {
	repo := newFakeRepo()
	out, _ := runCmd(repo, "list")
	if !strings.Contains(out, "Nenhuma") {
		t.Errorf("expected empty message, got %q", out)
	}
}

func TestEditOnlyChangesProvidedFlags(t *testing.T) {
	repo := newFakeRepo()
	seed(t, repo)

	if _, err := runCmd(repo, "edit", "1", "--title", "Deploy v2"); err != nil {
		t.Fatalf("edit failed: %v", err)
	}
	e := repo.entries[1]
	if e.Title != "Deploy v2" {
		t.Errorf("title = %q", e.Title)
	}
	// Untouched fields preserved.
	if e.Category != model.CategoryDelivery || e.Project != "Apollo" {
		t.Errorf("unrelated fields changed: %+v", e)
	}
	if got := e.OccurredAt.Format("2006-01-02"); got != "2025-01-10" {
		t.Errorf("date changed: %s", got)
	}
}

func TestEditReplacesTags(t *testing.T) {
	repo := newFakeRepo()
	seed(t, repo)

	if _, err := runCmd(repo, "edit", "1", "--tag", "devops", "--tag", "k8s"); err != nil {
		t.Fatalf("edit failed: %v", err)
	}
	got := repo.entries[1].TagNames()
	if len(got) != 2 || got[0] != "devops" || got[1] != "k8s" {
		t.Errorf("tags = %v", got)
	}
}

func TestEditNotFound(t *testing.T) {
	repo := newFakeRepo()
	_, err := runCmd(repo, "edit", "999", "--title", "x")
	if !errors.Is(err, model.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}

func TestRemoveWithYes(t *testing.T) {
	repo := newFakeRepo()
	seed(t, repo)
	if _, err := runCmd(repo, "rm", "1", "--yes"); err != nil {
		t.Fatalf("rm failed: %v", err)
	}
	if _, ok := repo.entries[1]; ok {
		t.Error("entry not removed")
	}
}

func TestSearch(t *testing.T) {
	repo := newFakeRepo()
	seed(t, repo)

	out, err := runCmd(repo, "search", "Rust")
	if err != nil {
		t.Fatalf("search failed: %v", err)
	}
	if !strings.Contains(out, "Curso de Rust") {
		t.Errorf("expected match\n%s", out)
	}
	if strings.Contains(out, "Deploy inicial") {
		t.Errorf("non-match present\n%s", out)
	}
}

func TestStats(t *testing.T) {
	repo := newFakeRepo()
	seed(t, repo)

	out, err := runCmd(repo, "stats")
	if err != nil {
		t.Fatalf("stats failed: %v", err)
	}
	for _, want := range []string{"Total de conquistas: 3", "Entregas & Projetos", "Sequência"} {
		if !strings.Contains(out, want) {
			t.Errorf("stats missing %q\n%s", want, out)
		}
	}
}

func TestBackupThenImportRoundTrip(t *testing.T) {
	src := newFakeRepo()
	seed(t, src)

	dir := t.TempDir()
	file := filepath.Join(dir, "backup.json")
	if _, err := runCmd(src, "backup", "--output", file); err != nil {
		t.Fatalf("backup failed: %v", err)
	}

	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatalf("read backup: %v", err)
	}
	var dump jsonBackup
	if err := json.Unmarshal(data, &dump); err != nil {
		t.Fatalf("invalid backup JSON: %v", err)
	}
	if dump.Version != 2 {
		t.Fatalf("backup version = %d, want 2", dump.Version)
	}
	if len(dump.Entries) != 3 {
		t.Fatalf("backup has %d entries, want 3", len(dump.Entries))
	}
	if len(dump.Categories) != 4 {
		t.Fatalf("backup has %d categories, want 4", len(dump.Categories))
	}

	dst := newFakeRepo()
	out, err := runCmd(dst, "import", "--file", file, "--format", "json")
	if err != nil {
		t.Fatalf("import failed: %v\n%s", err, out)
	}
	if len(dst.entries) != 3 {
		t.Fatalf("imported %d entries, want 3", len(dst.entries))
	}
}

func TestImportCSV(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "in.csv")
	csv := "title,category,date,project,tags,links\n" +
		"Palestra interna,collaboration,2025-04-01,DevRel,talk;go,\"Slides=https://slid.es/x\"\n"
	if err := os.WriteFile(file, []byte(csv), 0o644); err != nil {
		t.Fatal(err)
	}

	repo := newFakeRepo()
	if _, err := runCmd(repo, "import", "--file", file, "--format", "csv"); err != nil {
		t.Fatalf("import csv failed: %v", err)
	}
	if len(repo.entries) != 1 {
		t.Fatalf("want 1 entry, got %d", len(repo.entries))
	}
	e := repo.entries[1]
	if e.Category != model.CategoryCollaboration || e.Project != "DevRel" {
		t.Errorf("csv entry wrong: %+v", e)
	}
	if got := e.TagNames(); len(got) != 2 {
		t.Errorf("tags = %v", got)
	}
	if len(e.Links) != 1 || e.Links[0].Label != "Slides" {
		t.Errorf("links = %v", e.Links)
	}
}

func TestImportRequiresFile(t *testing.T) {
	repo := newFakeRepo()
	if _, err := runCmd(repo, "import", "--format", "json"); err == nil {
		t.Fatal("expected error for missing --file")
	}
}

func TestNewRootCmdHasSubcommands(t *testing.T) {
	root := NewRootCmd(newFakeRepo())
	if root.Name() != "skald" {
		t.Errorf("root name = %q", root.Name())
	}
	want := []string{"add", "list", "edit", "rm", "search", "stats", "import", "backup"}
	for _, w := range want {
		found := false
		for _, c := range root.Commands() {
			if c.Name() == w {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("missing subcommand %q", w)
		}
	}
}
