package model

import (
	"errors"
	"testing"
)

func TestEntryValidate(t *testing.T) {
	tests := []struct {
		name    string
		entry   Entry
		wantErr error
	}{
		{
			name:    "valid",
			entry:   Entry{Title: "Shipped feature X", Category: CategoryDelivery},
			wantErr: nil,
		},
		{
			name:    "empty title",
			entry:   Entry{Title: "   ", Category: CategoryDelivery},
			wantErr: ErrEmptyTitle,
		},
		{
			name:    "invalid category",
			entry:   Entry{Title: "ok", Category: Category("bogus")},
			wantErr: ErrInvalidCategory,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.entry.Validate(); !errors.Is(err, tt.wantErr) {
				t.Fatalf("Validate() = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestParseCategory(t *testing.T) {
	got, err := ParseCategory("  Delivery ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != CategoryDelivery {
		t.Fatalf("ParseCategory = %q, want %q", got, CategoryDelivery)
	}
	if _, err := ParseCategory("nope"); !errors.Is(err, ErrInvalidCategory) {
		t.Fatalf("expected ErrInvalidCategory, got %v", err)
	}
}

func TestParseCategoryPtBRAliases(t *testing.T) {
	tests := map[string]Category{
		"entrega":     CategoryDelivery,
		"Entregas":    CategoryDelivery,
		"IMPACTO":     CategoryImpact,
		"aprendizado": CategoryLearning,
		"colaboração": CategoryCollaboration,
		"colaboracao": CategoryCollaboration,
	}
	for in, want := range tests {
		got, err := ParseCategory(in)
		if err != nil {
			t.Errorf("ParseCategory(%q) error: %v", in, err)
			continue
		}
		if got != want {
			t.Errorf("ParseCategory(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestAllCategoriesValid(t *testing.T) {
	for _, c := range AllCategories() {
		if !c.Valid() {
			t.Errorf("category %q reported invalid", c)
		}
		if c.Label() == string(c) {
			t.Errorf("category %q has no human label", c)
		}
	}
}
