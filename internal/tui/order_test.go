package tui

import "testing"

func TestCycleSort(t *testing.T) {
	app := New(newFakeRepo(), nil)
	app.entries = sampleEntries() // "Migrei..." 2026-03-01, "Mentoria..." 2026-04-12

	// Default: date desc (newest first).
	if got := app.orderedEntries(); got[0].Title != "Mentoria de dois juniores" {
		t.Fatalf("date desc: first = %q", got[0].Title)
	}
	if app.sortLabel() != "Data ↓" {
		t.Fatalf("label = %q", app.sortLabel())
	}

	app.cycleSort() // date asc
	if got := app.orderedEntries(); got[0].Title != "Migrei o pipeline de CI" {
		t.Fatalf("date asc: first = %q", got[0].Title)
	}

	app.cycleSort() // title A–Z
	if got := app.orderedEntries(); got[0].Title != "Mentoria de dois juniores" {
		t.Fatalf("title asc: first = %q", got[0].Title)
	}
	if app.sortLabel() != "Título A–Z" {
		t.Fatalf("label = %q", app.sortLabel())
	}

	app.cycleSort() // title Z–A
	if got := app.orderedEntries(); got[0].Title != "Migrei o pipeline de CI" {
		t.Fatalf("title desc: first = %q", got[0].Title)
	}

	app.cycleSort() // wraps to date desc
	if app.sortMode != sortDateDesc {
		t.Fatalf("expected wrap to sortDateDesc, got %d", app.sortMode)
	}
}

// orderedEntries must not mutate the underlying entries slice order.
func TestOrderedEntriesNoMutation(t *testing.T) {
	app := New(newFakeRepo(), nil)
	app.entries = sampleEntries()
	first := app.entries[0].Title
	app.sortMode = sortTitleDesc
	_ = app.orderedEntries()
	if app.entries[0].Title != first {
		t.Fatal("orderedEntries mutated a.entries order")
	}
}
