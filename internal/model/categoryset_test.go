package model

import "testing"

// restoreDefaults resets the global registry after loader tests.
func restoreDefaults() {
	SetCategoryLoader(nil)
	setRegistry(DefaultCategories())
}

func TestCategoryLoaderLazyAndReload(t *testing.T) {
	defer restoreDefaults()

	calls := 0
	set := []CategoryInfo{
		{Slug: "oss", Label: "Open Source", Position: 0, Aliases: []string{"código aberto"}},
		{Slug: "talks", Label: "Palestras", Position: 1},
	}
	SetCategoryLoader(func() ([]CategoryInfo, error) {
		calls++
		return set, nil
	})

	if calls != 0 {
		t.Fatal("loader must not run before the first lookup")
	}
	if got := AllCategories(); len(got) != 2 || got[0] != "oss" {
		t.Fatalf("loader-backed set not active: %v", got)
	}
	_ = AllCategories()
	if calls != 1 {
		t.Fatalf("loader should run once, ran %d times", calls)
	}

	if c, err := ParseCategory("Código Aberto"); err != nil || c != "oss" {
		t.Fatalf("custom alias not resolved: %v %v", c, err)
	}
	if Category("talks").Label() != "Palestras" {
		t.Fatal("custom label not applied")
	}
	if Category("delivery").Valid() {
		t.Fatal("old default should not be valid under the custom set")
	}
	if Category("delivery").Label() != "delivery" {
		t.Fatal("unknown category must fall back to its slug as label")
	}

	// Mutations reload on next lookup.
	set = append(set, CategoryInfo{Slug: "oss2", Label: "OSS 2", Position: 2})
	ReloadCategories()
	if got := AllCategories(); len(got) != 3 {
		t.Fatalf("reload did not pick up changes: %v", got)
	}
	if calls != 2 {
		t.Fatalf("expected 2 loader runs, got %d", calls)
	}
}

func TestCategoryLoaderErrorFallsBack(t *testing.T) {
	defer restoreDefaults()

	SetCategoryLoader(func() ([]CategoryInfo, error) {
		return nil, ErrCategoryNotFound
	})
	if got := AllCategories(); len(got) != 4 {
		t.Fatalf("loader error must keep the defaults, got %v", got)
	}
}
