package cli

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/carloslimasis/skald/internal/model"
)

func TestCategoryList(t *testing.T) {
	out, err := runCmd(newFakeRepo(), "category", "list")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"delivery", "Entregas & Projetos", "impacto", "CONQUISTAS"} {
		if !strings.Contains(out, want) {
			t.Errorf("list output missing %q:\n%s", want, out)
		}
	}
}

func TestCategoryAdd(t *testing.T) {
	repo := newFakeRepo()
	out, err := runCmd(repo, "category", "add", "open-source", "--label", "Open Source", "--alias", "oss")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	cats, _ := repo.Categories(context.Background())
	if len(cats) != 5 || cats[4].Slug != "open-source" || cats[4].Label != "Open Source" {
		t.Fatalf("category not created: %+v", cats)
	}

	if _, err := runCmd(repo, "category", "add", "INVÁLIDO"); err == nil {
		t.Fatal("invalid slug must be rejected")
	}
	if _, err := runCmd(repo, "category", "add", "open-source"); err == nil {
		t.Fatal("duplicate slug must be rejected")
	}
}

func TestCategoryRenameCascades(t *testing.T) {
	repo := newFakeRepo()
	seed(t, repo)

	out, err := runCmd(repo, "category", "rename", "delivery", "shipping", "--label", "Entregas")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	entries, _ := repo.List(context.Background(), model.Filter{})
	for _, e := range entries {
		if e.Category == "delivery" {
			t.Fatalf("entry %d still references the old slug", e.ID)
		}
	}
	if _, err := runCmd(repo, "category", "rename", "ghost", "x"); err == nil {
		t.Fatal("renaming a missing category must fail")
	}
}

func TestCategoryRemove(t *testing.T) {
	repo := newFakeRepo()
	seed(t, repo) // seeds entries including delivery ones

	// In use without --reassign: blocked with a pt-BR message.
	out, err := runCmd(repo, "category", "rm", "delivery")
	if err == nil {
		t.Fatalf("expected in-use error, got output:\n%s", out)
	}
	if !strings.Contains(err.Error(), "--reassign") {
		t.Fatalf("error should mention --reassign, got: %v", err)
	}

	// With --reassign: entries move.
	if out, err := runCmd(repo, "category", "rm", "delivery", "--reassign", "impact"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	entries, _ := repo.List(context.Background(), model.Filter{})
	for _, e := range entries {
		if e.Category == "delivery" {
			t.Fatal("entries were not reassigned")
		}
	}
}

// TestImportLegacyArray guards the pre-v2 backup shape (bare entry array).
func TestImportLegacyArray(t *testing.T) {
	legacy := `[{"title":"Antigo","occurred_at":"2026-01-15","category":"delivery"}]`
	file := filepath.Join(t.TempDir(), "old.json")
	if err := os.WriteFile(file, []byte(legacy), 0o644); err != nil {
		t.Fatal(err)
	}
	repo := newFakeRepo()
	out, err := runCmd(repo, "import", "--file", file, "--format", "json")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	entries, _ := repo.List(context.Background(), model.Filter{})
	if len(entries) != 1 || entries[0].Title != "Antigo" {
		t.Fatalf("legacy import failed: %+v", entries)
	}
}
