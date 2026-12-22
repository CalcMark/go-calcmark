package document

import (
	"fmt"
	"strings"
	"testing"

	"github.com/CalcMark/go-calcmark/v2/spec/document"
)

func evaluated(t *testing.T, source string) *document.Document {
	t.Helper()
	doc, err := document.NewDocument(source)
	if err != nil {
		t.Fatal(err)
	}
	_ = NewEvaluator().Evaluate(doc) // the diagnostics carry the errors
	return doc
}

func allDiagnostics(doc *document.Document) []document.Diagnostic {
	var out []document.Diagnostic
	for _, node := range doc.GetBlocks() {
		switch b := node.Block.(type) {
		case *document.CalcBlock:
			out = append(out, b.Diagnostics()...)
		case *document.TextBlock:
			out = append(out, b.Diagnostics()...)
		}
	}
	return out
}

func globalsDoc(settings, body string) string {
	if settings == "" {
		return body + "\n"
	}
	return "---\ncalcmark:\n" + settings + "\n---\n" + body + "\n"
}

// Every `@name` that can't be used says why, once, on the name itself, and
// a mention says nothing (go-calcmark#250 S2 to S5 and S7).
func TestShorthandMessages(t *testing.T) {
	const globals = "  globals:\n    tax_rate: 8%\n    dist: 5 km"
	const named = "  globals:\n    scale: 5"
	tests := []struct {
		name, settings, body string
		severity, message    string // "" when nothing should be said
		col, end             int    // 1-indexed columns
	}{
		{"mention", globals, "@sam", "", "", 0, 0},
		{"mention with prose", globals, "@sam thanks for the help", "", "", 0, 0},
		{"css", globals, "@media print", "", "", 0, 0},
		{"package", globals, "@types/node", "", "", 0, 0},
		{"mention, no globals", "", "@sam thanks", "", "", 0, 0},
		{"prose after a near miss", globals, "@tax_rat is due", "", "", 0, 0},
		{"mention then a word, near miss", globals, "@dis thanks", "", "", 0, 0},

		{"near miss", globals, "@tax_rat * 100", "hint", `no global named "tax_rat": did you mean "@tax_rate"?`, 1, 9},
		{"near miss alone", globals, "@tax_rat", "hint", `no global named "tax_rat": did you mean "@tax_rate"?`, 1, 9},
		{"capitals", globals, "  @Tax_Rate * 100", "hint", `no global named "Tax_Rate": did you mean "@tax_rate"?`, 3, 12},
		{"prose after a global", globals, "@tax_rate is what we pay", "hint",
			`this line is text: "@tax_rate" is a global, but CalcMark can't read "is what we pay" as a calculation`, 1, 10},

		{"unknown in a sum", globals, "x = 100 * @nope", "error", `undefined global "@nope"; defined globals: @tax_rate, @dist`, 11, 16},
		{"near miss in a sum", globals, "x = 100 * @tax_rat", "error", `undefined global "@tax_rat"; did you mean "@tax_rate"?`, 11, 19},
		{"capitals in a sum", globals, "x = 100 * @Tax_Rate", "error", `undefined global "@Tax_Rate"; did you mean "@tax_rate"?`, 11, 20},
		{"no globals", "", "x = 100 * @nope", "error", "@nope is not defined: add nope under 'globals:' in frontmatter", 11, 16},
		{"in a fence", globals, "```cm\n@sam\n```", "error", `undefined global "@sam"; defined globals: @tax_rate, @dist`, 1, 5},
		{"long form", globals, "x = 100 * @globals.nope", "error", "undefined global 'nope'; defined globals: tax_rate, dist", 11, 24},

		{"scale unset, global named scale", named, "x = @scale", "error",
			`@scale is the scale factor, and 'scale:' isn't set in frontmatter; did you mean "@globals.scale"?`, 5, 11},
		{"scale unset", globals, "x = @scale", "error", "@scale requires 'scale:' in frontmatter", 5, 11},
		{"near miss of a global named scale", named, "x = @scal", "error", `undefined global "@scal"; did you mean "@globals.scale"?`, 5, 10},
		{"unknown, a global named scale", named, "x = @nope", "error", `undefined global "@nope"; defined globals: @globals.scale`, 5, 10},

		{"assigning", globals, "@tax_rate = 5", "error", `"@tax_rate" is set under 'globals:' in frontmatter, not in a calculation`, 1, 10},
		{"assigning the long form", globals, "@globals.tax_rate = 5", "error", `"@globals.tax_rate" is set under 'globals:' in frontmatter, not in a calculation`, 1, 18},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			diags := allDiagnostics(evaluated(t, globalsDoc(tt.settings, tt.body)))
			if tt.message == "" {
				if len(diags) != 0 {
					t.Fatalf("got %+v, want nothing", diags)
				}
				return
			}
			if len(diags) != 1 {
				t.Fatalf("got %d diagnostics %+v, want 1", len(diags), diags)
			}
			d := diags[0]
			if d.Severity != tt.severity || d.Message != tt.message {
				t.Errorf("got  %s %s\nwant %s %s", d.Severity, d.Message, tt.severity, tt.message)
			}
			if d.Column != tt.col || d.EndColumn != tt.end {
				t.Errorf("columns %d-%d, want %d-%d", d.Column, d.EndColumn, tt.col, tt.end)
			}
		})
	}
}

// The short and long forms give the same result wherever either is
// accepted, and @scale stays the scale factor (go-calcmark#250 S1, S2).
func TestShorthandResults(t *testing.T) {
	const settings = "  scale:\n    factor: 2\n    unit_categories: [Mass]\n  globals:\n    tax_rate: 8%\n    dist: 5 km\n    scale: 5\n    price: $40\n    start: Jan 3 2027"
	tests := []struct{ short, long string }{
		{"100 * @tax_rate", "100 * @globals.tax_rate"},
		{"@dist in m", "@globals.dist in m"},
		{"@dist * 3", "@globals.dist * 3"},
		{"@price + @tax_rate", "@globals.price + @globals.tax_rate"},
		{"@start + 2 weeks", "@globals.start + 2 weeks"},
		{"-@price", "-@globals.price"},
		{"~@price", "~@globals.price"},
		{"sum(@price, $2)", "sum(@globals.price, $2)"},
		{"2 * @dist in m", "2 * @globals.dist in m"},
		{"@scale", "2"},
		{"@globals.scale", "5"},
	}
	for _, tt := range tests {
		t.Run(tt.short, func(t *testing.T) {
			doc := evaluated(t, globalsDoc(settings, fmt.Sprintf("a = %s\nb = %s", tt.short, tt.long)))
			if d := allDiagnostics(doc); len(d) != 0 {
				t.Fatalf("unexpected diagnostics: %+v", d)
			}
			res := doc.GetBlocks()[0].Block.(*document.CalcBlock).Results()
			if res[0] == nil || res[0].String() != res[1].String() {
				t.Errorf("%s = %v, but %s = %v", tt.short, res[0], tt.long, res[1])
			}
		})
	}
}

// Text that was never meant to calculate gets no hint: code samples, and
// everything outside a cm fence in an embedded document.
func TestNoShorthandHintWhereNothingCalculates(t *testing.T) {
	const globals = "  globals:\n    tax_rate: 8%"
	tests := []struct{ name, settings, body string }{
		{"code fence", globals, "```css\n@tax_rat * 100\n@tax_rate is due\n```"},
		{"indented code", globals, "Like this:\n\n    @tax_rat * 100"},
		{"embedded document", "  mode: embedded\n" + globals, "@tax_rat * 100\n@tax_rate is due"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if d := allDiagnostics(evaluated(t, globalsDoc(tt.settings, tt.body))); len(d) != 0 {
				t.Errorf("got %+v, want nothing", d)
			}
		})
	}
}

func TestShorthandInProse(t *testing.T) {
	doc := evaluated(t, globalsDoc("  scale: 2\n  globals:\n    tax_rate: 8%\n    scale: 5",
		"The rate is {{@tax_rate}}, {{ @scale }} and {{@globals.scale}}, not {{@nope}}."))
	got := strings.Join(doc.GetBlocks()[0].Block.(*document.TextBlock).InterpolatedSource(), "\n")
	want := "The rate is 8%, 2 and 5, not {{@nope}}."
	if strings.TrimSpace(got) != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}
