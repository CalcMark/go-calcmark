package lsp

import (
	"slices"
	"strings"
	"testing"

	protocol "github.com/tliron/glsp/protocol_3_16"
)

const shorthandDoc = "---\ncalcmark:\n  globals:\n    tax_rate: 8%\n    dist: 5 km\n---\n"

func TestShorthandQuickFixes(t *testing.T) {
	named := "---\ncalcmark:\n  globals:\n    scale: 5\n---\n"
	tests := []struct{ name, frontmatter, line, want string }{
		{"line of its own", shorthandDoc, "@tax_rat * 100", "@tax_rate * 100"},
		{"in a sum", shorthandDoc, "x = 100 * @tax_rat", "x = 100 * @tax_rate"},
		{"global named scale", named, "x = 2 * @scale", "x = 2 * @globals.scale"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := fixedSources(t, tt.frontmatter+tt.line+"\n")
			if want := []string{tt.frontmatter + tt.want + "\n"}; !slices.Equal(got, want) {
				t.Fatalf("fixes give %q, want %q", got, want)
			}
			if snap := NewServer().evaluate(got[0]); len(snap.Diagnostics) != 0 {
				t.Errorf("the fixed line still has %+v", snap.Diagnostics)
			}
		})
	}
}

func TestShorthandCompletion(t *testing.T) {
	tests := []struct {
		line string
		want []string // labels that start with "@"
	}{
		{"@ta", []string{"@tax_rate"}},
		{"x = 5 * @ta", []string{"@tax_rate"}},
		{"The rate is {{@ta", []string{"@tax_rate"}},
		{"sam@ta", nil},
	}
	for _, tt := range tests {
		t.Run(tt.line, func(t *testing.T) {
			var items []protocol.CompletionItem
			localAnswer(t, shorthandDoc+tt.line, "textDocument/completion", protocol.CompletionParams{
				TextDocumentPositionParams: protocol.TextDocumentPositionParams{
					TextDocument: protocol.TextDocumentIdentifier{URI: "file:///a.cm"},
					Position:     protocol.Position{Line: 6, Character: protocol.UInteger(len(tt.line))},
				},
			}, &items)
			var got []string
			for _, it := range items {
				if strings.HasPrefix(it.Label, "@") {
					got = append(got, it.Label)
					if *it.Detail != "8%" {
						t.Errorf("detail = %q, want 8%%", *it.Detail)
					}
				}
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("offers %q, want %q", got, tt.want)
			}
		})
	}
}

func TestShorthandHover(t *testing.T) {
	tests := []struct {
		line string
		col  uint32
		want string // "" for no hover
	}{
		{"x = 5 * @tax_rate", 8, "8%"},
		{"x = 5 * @tax_rate", 12, "8%"},
		{"x = 5 * @globals.tax_rate", 11, "8%"},
		{"x = 5 * @globals.tax_rate", 20, "8%"},
		{"@sam says hi", 2, ""},
		{"mail sam@tax_rate", 11, ""},
	}
	for _, tt := range tests {
		t.Run(tt.line, func(t *testing.T) {
			got := hoverContent(t, shorthandDoc+tt.line+"\n", 6, tt.col)
			if tt.want == "" {
				if got != "" {
					t.Errorf("got %q, want no hover", got)
				}
				return
			}
			if !strings.Contains(got, tt.want) || !strings.Contains(got, "globals:") {
				t.Errorf("got %q, want the value %s and where it is set", got, tt.want)
			}
		})
	}
}
