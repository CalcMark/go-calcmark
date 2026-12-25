package editor

import "testing"

func TestSuggestionKind(t *testing.T) {
	tests := []struct {
		category string
		want     string
	}{
		// Explicit function categories
		{"Math", "function"},
		{"Conversion", "function"},
		{"Network", "function"},
		{"Storage", "function"},
		{"Capacity", "function"},
		{"Growth", "function"},

		// Special categories
		{"example", "phrase"},
		{"variable", "variable"},

		{"directive", "directive"},

		// Units carry the quantity they measure
		{"Mass", "unit"},
		{"Length", "unit"},
	}

	for _, tt := range tests {
		t.Run(tt.category, func(t *testing.T) {
			got := suggestionKind(tt.category)
			if got != tt.want {
				t.Errorf("suggestionKind(%q) = %q, want %q", tt.category, got, tt.want)
			}
		})
	}
}
