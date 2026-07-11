package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSaveExportWritesFile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	app := New(newFakeRepo(), nil)
	app.export.setResult("# Documento\n\nConteúdo.", nil)

	msg := app.saveExport()()
	st, ok := msg.(statusMsg)
	if !ok || st.isErr {
		t.Fatalf("unexpected message: %#v", msg)
	}
	want := filepath.Join(home, "skald-export-"+time.Now().Format("2006-01-02")+".md")
	if !strings.Contains(st.text, want) {
		t.Fatalf("status %q does not mention %q", st.text, want)
	}
	data, err := os.ReadFile(want)
	if err != nil {
		t.Fatalf("export file not written: %v", err)
	}
	if string(data) != "# Documento\n\nConteúdo." {
		t.Fatalf("unexpected content: %q", data)
	}
}

func TestSaveExportNothingToSave(t *testing.T) {
	app := New(newFakeRepo(), nil)
	msg := app.saveExport()()
	st, ok := msg.(statusMsg)
	if !ok || !st.isErr {
		t.Fatalf("expected error status, got %#v", msg)
	}
}
