package features

import (
	"slices"
	"testing"
)

// Typing "@" lists each global in its short form with its value; the long
// form is still there for those who type it (go-calcmark#250 S8).
func TestDirectiveSuggestionsOfferTheShortForm(t *testing.T) {
	globals := map[string]string{"tax_rate": "8%", "dist": "5 km", "scale": "5", "globals": "7"}
	tests := []struct {
		prefix string
		want   []string // inserted text, in order
	}{
		{"@", []string{"@scale", "@dist", "@globals.globals", "@globals.scale", "@tax_rate", "@globals."}},
		{"@ta", []string{"@tax_rate"}},
		{"@TA", []string{"@tax_rate"}},
		{"@sc", []string{"@scale", "@globals.scale"}},
		{"@g", []string{"@globals.globals", "@globals."}},
		{"@globals.t", []string{"@globals.tax_rate"}},
		{"@zz", nil},
		{"ta", nil},
	}
	for _, tt := range tests {
		t.Run(tt.prefix, func(t *testing.T) {
			var got []string
			for _, s := range DirectiveSuggestions(tt.prefix, "2", globals) {
				got = append(got, s.InsertText)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}

	if s := DirectiveSuggestions("@ta", "", globals); len(s) != 1 || s[0].Description != "8%" {
		t.Errorf("the suggestion should show the value 8%%, got %+v", s)
	}
}
