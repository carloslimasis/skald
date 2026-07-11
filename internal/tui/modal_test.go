package tui

import (
	"bytes"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/exp/teatest"
)

// TestCtrlCQuitsInsideConfirmModal guards against ctrl+c being swallowed while
// the delete-confirmation modal is open.
func TestCtrlCQuitsInsideConfirmModal(t *testing.T) {
	app := New(newFakeRepo(sampleEntries()...), nil)
	tm := teatest.NewTestModel(t, app, teatest.WithInitialTermSize(90, 24))
	teatest.WaitFor(t, tm.Output(), func(b []byte) bool {
		return bytes.Contains(b, []byte("Migrei o pipeline de CI"))
	}, teatest.WithDuration(3*time.Second))

	tm.Send(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	teatest.WaitFor(t, tm.Output(), func(b []byte) bool {
		return bytes.Contains(b, []byte("Excluir conquista?"))
	}, teatest.WithDuration(3*time.Second))

	tm.Send(tea.KeyMsg{Type: tea.KeyCtrlC})
	tm.WaitFinished(t, teatest.WithFinalTimeout(3*time.Second))
}
