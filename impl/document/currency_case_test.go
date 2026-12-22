package document

import (
	"testing"

	"github.com/CalcMark/go-calcmark/v2/spec/document"
)

// caseDiagnostics evaluates source and returns its currency-case
// diagnostics, in line order.
func caseDiagnostics(t *testing.T, source string) []document.Diagnostic {
	t.Helper()
	doc, err := document.NewDocument(source)
	if err != nil {
		t.Fatal(err)
	}
	_ = NewEvaluator().Evaluate(doc) // the diagnostics carry the errors
	var out []document.Diagnostic
	for _, node := range doc.GetBlocks() {
		if cb, ok := node.Block.(*document.CalcBlock); ok {
			for _, d := range cb.Diagnostics() {
				if d.Code == DiagCurrencyCase {
					out = append(out, d)
				}
			}
		}
	}
	return out
}

// A line that fails only because its currency codes are not in capitals
// says so and shows the whole expression fixed; a line that works says so
// only for codes the document has rates for (go-calcmark#243 C5, C6).
func TestCurrencyCaseSuggestion(t *testing.T) {
	const lead = "Currency codes are written in capitals: did you mean "
	one := []string{"GBP_USD: 1.25"}

	tests := []struct {
		name     string
		rates    []string
		body     string
		severity string // "" when nothing should be said
		message  string
		col, end int // 1-indexed rune columns
	}{
		{"both codes", one, "32 gbp in usd", "error", lead + `"32 GBP in USD"?`, 1, 14},
		{"to", one, "32 gbp to usd", "error", lead + `"32 GBP to USD"?`, 1, 14},
		{"as", one, "32 gbp as usd", "error", lead + `"32 GBP as USD"?`, 1, 14},
		{"mixed case", one, "32 Gbp in Usd", "error", lead + `"32 GBP in USD"?`, 1, 14},
		{"target only", one, "total = £32 in usd", "error", lead + `"£32 in USD"?`, 9, 19},
		{"source only", one, "32 gbp in USD", "error", lead + `"32 GBP in USD"?`, 1, 14},
		{"one side of a sum", one, "32 gbp + 5 GBP", "error", lead + `"32 GBP + 5 GBP"?`, 1, 15},
		{"no rates yet", nil, "32 gbp in usd", "error", lead + `"32 GBP in USD"?`, 1, 14},
		{"code that is also a word", nil, "32 try in usd", "error", lead + `"32 TRY in USD"?`, 1, 14},

		{"working line, code in rates", one, "32 gbp", "hint", lead + `"32 GBP"?`, 1, 7},
		{"working assignment", one, "p = 32 gbp", "hint", lead + `"32 GBP"?`, 5, 11},
		{"working line, no rates", nil, "32 gbp", "", "", 0, 0},
		{"working line, other rates", []string{"USD_EUR: 0.9"}, "32 gbp", "", "", 0, 0},
		{"everyday words", one, "50 mad", "", "", 0, 0},
		{"everyday words 2", one, "3 all", "", "", 0, 0},

		{"already capitals", one, "32 GBP in USD", "", "", 0, 0},
		{"a unit that is also a code", one, "2 cup in ml", "", "", 0, 0},
		{"capitals would not help", one, "10 gbp + 5 usd", "", "", 0, 0},
		{"a name is left alone", one, "usd = 3\nusd * 2", "", "", 0, 0},
		{"a name as the target", one, "usd = 3\n32 GBP in usd", "", "", 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := caseDiagnostics(t, withRates(tt.rates, tt.body))
			if tt.severity == "" {
				if len(got) != 0 {
					t.Errorf("%q: want nothing, got %q", tt.body, got[0].Message)
				}
				return
			}
			if len(got) != 1 {
				t.Fatalf("%q: want 1 diagnostic, got %d", tt.body, len(got))
			}
			d := got[0]
			if d.Severity != tt.severity || d.Message != tt.message {
				t.Errorf("%q: got %s %q, want %s %q", tt.body, d.Severity, d.Message, tt.severity, tt.message)
			}
			if d.Column != tt.col || d.EndColumn != tt.end {
				t.Errorf("%q: columns %d..%d, want %d..%d", tt.body, d.Column, d.EndColumn, tt.col, tt.end)
			}
		})
	}
}

// The suggestion replaces the old error instead of joining it, points at
// the document line, and leaves a working line's value alone.
func TestCurrencyCaseReplacesTheError(t *testing.T) {
	source := withRates([]string{"GBP_USD: 1.25"}, "a = 1\n32 gbp in usd")
	doc, err := document.NewDocument(source)
	if err != nil {
		t.Fatal(err)
	}
	_ = NewEvaluator().Evaluate(doc)
	cb := doc.GetBlocks()[0].Block.(*document.CalcBlock)
	if n := len(cb.Diagnostics()); n != 1 {
		t.Fatalf("want 1 diagnostic, got %d: %+v", n, cb.Diagnostics())
	}
	if d := cb.Diagnostics()[0]; d.Line != 2 || d.DocLine != 7 {
		t.Errorf("line %d, document line %d; want 2 and 7", d.Line, d.DocLine)
	}
	if got := evalLast(t, []string{"GBP_USD: 1.25"}, "32 gbp"); got != "32 gbp" {
		t.Errorf("32 gbp shows %q, want it unchanged", got)
	}
}

// A line that only uses the failed value is blocked, not misspelled: it
// gets no capitals fix of its own.
func TestCurrencyCaseStaysOnItsLine(t *testing.T) {
	source := withRates([]string{"GBP_USD: 1.25"}, "a = 32 gbp in usd\nb = a * 2")
	got := caseDiagnostics(t, source)
	if len(got) != 1 || got[0].Line != 1 {
		t.Errorf("want one finding, on line 1, got %+v", got)
	}
}
