package store

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/carloslimasis/skald/internal/model"
)

func openTestStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func TestCategoriesSeeded(t *testing.T) {
	s := openTestStore(t)
	cats, err := s.Categories(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(cats) != 4 {
		t.Fatalf("want 4 seeded categories, got %d", len(cats))
	}
	if cats[0].Slug != model.CategoryDelivery || cats[0].Label == "" {
		t.Fatalf("unexpected first category: %+v", cats[0])
	}
	// pt-BR spellings plus the English one (migration 0003).
	if len(cats[3].Aliases) != 3 {
		t.Fatalf("collaboration should carry 3 aliases, got %v", cats[3].Aliases)
	}
}

func TestCreateCategory(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()

	err := s.CreateCategory(ctx, model.CategoryInfo{Slug: "oss", Label: "Open Source", Aliases: []string{"código aberto"}})
	if err != nil {
		t.Fatal(err)
	}
	cats, _ := s.Categories(ctx)
	if len(cats) != 5 || cats[4].Slug != "oss" || cats[4].Position != 4 {
		t.Fatalf("new category should append at the end: %+v", cats)
	}

	if err := s.CreateCategory(ctx, model.CategoryInfo{Slug: "oss", Label: "dup"}); !errors.Is(err, model.ErrCategoryExists) {
		t.Fatalf("duplicate slug: want ErrCategoryExists, got %v", err)
	}
	if err := s.CreateCategory(ctx, model.CategoryInfo{Slug: "aberto", Label: "x", Aliases: []string{"impacto"}}); !errors.Is(err, model.ErrCategoryExists) {
		t.Fatalf("alias collision: want ErrCategoryExists, got %v", err)
	}

	for i := len(cats); i < model.MaxCategories; i++ {
		if err := s.CreateCategory(ctx, model.CategoryInfo{Slug: model.Category(rune('a'+i)) + "cat", Label: "c"}); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.CreateCategory(ctx, model.CategoryInfo{Slug: "overflow", Label: "x"}); !errors.Is(err, model.ErrCategoryLimit) {
		t.Fatalf("limit: want ErrCategoryLimit, got %v", err)
	}
}

func TestRenameCategoryCascades(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()

	e := &model.Entry{Title: "x", Category: model.CategoryDelivery, OccurredAt: time.Now()}
	if err := s.Create(ctx, e); err != nil {
		t.Fatal(err)
	}

	err := s.UpdateCategory(ctx, model.CategoryDelivery, model.CategoryInfo{
		Slug: "shipping", Label: "Entregas", Position: 0, Aliases: []string{"entrega"},
	})
	if err != nil {
		t.Fatal(err)
	}

	got, err := s.Get(ctx, e.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Category != "shipping" {
		t.Fatalf("rename must cascade to entries, got %q", got.Category)
	}

	if err := s.UpdateCategory(ctx, "ghost", model.CategoryInfo{Slug: "ghost"}); !errors.Is(err, model.ErrCategoryNotFound) {
		t.Fatalf("want ErrCategoryNotFound, got %v", err)
	}
}

func TestDeleteCategory(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()

	e := &model.Entry{Title: "x", Category: model.CategoryLearning, OccurredAt: time.Now()}
	if err := s.Create(ctx, e); err != nil {
		t.Fatal(err)
	}

	if err := s.DeleteCategory(ctx, model.CategoryLearning, ""); !errors.Is(err, model.ErrCategoryInUse) {
		t.Fatalf("in-use without reassign: want ErrCategoryInUse, got %v", err)
	}

	if err := s.DeleteCategory(ctx, model.CategoryLearning, model.CategoryDelivery); err != nil {
		t.Fatal(err)
	}
	got, _ := s.Get(ctx, e.ID)
	if got.Category != model.CategoryDelivery {
		t.Fatalf("entries must be reassigned, got %q", got.Category)
	}
	cats, _ := s.Categories(ctx)
	if len(cats) != 3 {
		t.Fatalf("want 3 categories after delete, got %d", len(cats))
	}

	// Unused category deletes without reassign.
	if err := s.DeleteCategory(ctx, model.CategoryImpact, ""); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteCategory(ctx, "ghost", ""); !errors.Is(err, model.ErrCategoryNotFound) {
		t.Fatalf("want ErrCategoryNotFound, got %v", err)
	}
}
