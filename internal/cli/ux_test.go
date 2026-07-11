package cli

import (
	"errors"
	"strings"
	"testing"

	"github.com/carloslimasis/skald/internal/model"
)

func TestTranslateError(t *testing.T) {
	tests := []struct {
		in   error
		want string
	}{
		{model.ErrInvalidCategory, "categoria inválida"},
		{model.ErrEmptyTitle, "título é obrigatório"},
		{model.ErrNotFound, "conquista não encontrada"},
	}
	for _, tt := range tests {
		got := TranslateError(tt.in)
		if !strings.Contains(got.Error(), tt.want) {
			t.Errorf("TranslateError(%v) = %q, want contains %q", tt.in, got, tt.want)
		}
	}
	if got := TranslateError(TranslateError(model.ErrInvalidCategory)); !strings.Contains(got.Error(), "delivery") {
		t.Errorf("category error must list valid slugs, got %q", got)
	}
	passthrough := errors.New("boom")
	if TranslateError(passthrough) != passthrough {
		t.Error("unknown errors must pass through unchanged")
	}
	if TranslateError(nil) != nil {
		t.Error("nil must stay nil")
	}
}

func TestFitRows(t *testing.T) {
	long := strings.Repeat("t", 120)
	rows := [][]string{{"1", "2026-07-11", "Impacto & Métricas", long, strings.Repeat("p", 40), "a, b, c"}}
	fitRows(rows, 100)

	total := 7
	for i, cell := range rows[0] {
		w := len([]rune(cell))
		total += w
		if i == colTitle && !strings.HasSuffix(cell, "…") {
			t.Errorf("title should be truncated with ellipsis, got %q", cell)
		}
	}
	if total > 100 {
		t.Errorf("row still exceeds width: %d > 100", total)
	}

	// Narrow content must be left untouched.
	short := [][]string{{"1", "2026-07-11", "Impacto & Métricas", "curto", "proj", "tag"}}
	fitRows(short, 100)
	if short[0][colTitle] != "curto" {
		t.Errorf("short title must not change, got %q", short[0][colTitle])
	}
}

func TestTruncateCell(t *testing.T) {
	if got := truncateCell("ação com acentuação", 8); got != "ação co…" {
		t.Errorf("truncateCell = %q", got)
	}
	if got := truncateCell("ok", 10); got != "ok" {
		t.Errorf("no-op truncate changed value: %q", got)
	}
}
