package tui

import (
	"bytes"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/exp/teatest"

	"github.com/carloslimasis/skald/internal/i18n"
)

func TestLocalizeListView(t *testing.T) {
	if got := localizeListView("No " + i18n.T("tui.list.itemPlural") + "."); got != i18n.T("tui.bubbles.noItems") {
		t.Fatalf("body = %q", got)
	}
	if got := localizeListView("2 conquistas"); got != "2 conquistas" {
		t.Fatalf("count line must be untouched, got %q", got)
	}
	if got := localizeListView("Nothing matched"); got != "Nada encontrado" {
		t.Fatalf("filtering = %q", got)
	}
	if got := localizeListView("1 filtered"); got != "1 oculta" {
		t.Fatalf("filtered singular = %q", got)
	}
	if got := localizeListView("3 filtered"); got != "3 ocultas" {
		t.Fatalf("filtered plural = %q", got)
	}
}

// TestFilterNoMatchLocalized drives the text filter to a no-match state and
// asserts the rendered frame shows pt-BR text, never the bubbles English one.
func TestFilterNoMatchLocalized(t *testing.T) {
	app := New(newFakeRepo(sampleEntries()...), nil)
	tm := teatest.NewTestModel(t, app, teatest.WithInitialTermSize(90, 18))
	teatest.WaitFor(t, tm.Output(), func(b []byte) bool {
		return bytes.Contains(b, []byte("Migrei o pipeline de CI"))
	}, teatest.WithDuration(3*time.Second))

	tm.Send(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	for _, r := range "zzz" {
		tm.Send(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	teatest.WaitFor(t, tm.Output(), func(b []byte) bool {
		return bytes.Contains(b, []byte("Nada encontrado"))
	}, teatest.WithDuration(3*time.Second))

	tm.Send(tea.KeyMsg{Type: tea.KeyEsc})
	tm.Send(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	tm.WaitFinished(t, teatest.WithFinalTimeout(3*time.Second))
}
