package tui

import (
	"testing"

	"github.com/carloslimasis/skald/internal/model"
)

// newFilterApp builds an app with entries pre-loaded (bypassing async load).
func newFilterApp() *App {
	app := New(newFakeRepo(), nil)
	app.entries = sampleEntries() // Delivery + Collaboration
	return app
}

func TestCategoryFilterToggle(t *testing.T) {
	app := newFilterApp()

	if got := len(app.visibleEntries()); got != 2 {
		t.Fatalf("no filter: want 2 visible, got %d", got)
	}
	if app.categoryFiltered() {
		t.Fatal("no filter should be active initially")
	}

	// Filter to Entregas & Projetos (index 1) -> only the delivery entry.
	app.toggleCategory(1)
	vis := app.visibleEntries()
	if len(vis) != 1 || vis[0].Category != model.CategoryDelivery {
		t.Fatalf("delivery filter: want 1 delivery entry, got %+v", vis)
	}
	if !app.categoryFiltered() {
		t.Fatal("filter should be active after toggle")
	}
	if got := app.countLabel(); got != "1 de 2 conquistas" {
		t.Fatalf("countLabel = %q, want %q", got, "1 de 2 conquistas")
	}

	// Add Impacto & Métricas (index 2), which has no entries -> still 1 (union).
	app.toggleCategory(2)
	if got := len(app.visibleEntries()); got != 1 {
		t.Fatalf("delivery+impact filter: want 1 visible, got %d", got)
	}

	// Toggle delivery back off -> only impact selected, which is empty.
	app.toggleCategory(1)
	if got := len(app.visibleEntries()); got != 0 {
		t.Fatalf("impact-only filter: want 0 visible, got %d", got)
	}

	// Clear -> everything visible again.
	app.clearCategoryFilter()
	if got := len(app.visibleEntries()); got != 2 {
		t.Fatalf("cleared: want 2 visible, got %d", got)
	}
	if app.categoryFiltered() {
		t.Fatal("filter should be inactive after clear")
	}
}

func TestToggleCategoryOutOfRange(t *testing.T) {
	app := newFilterApp()
	app.toggleCategory(0)
	app.toggleCategory(99)
	if app.categoryFiltered() {
		t.Fatal("out-of-range indices must not activate a filter")
	}
}
