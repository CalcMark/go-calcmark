package document

import (
	"strings"
	"testing"

	calcmarkDoc "github.com/CalcMark/go-calcmark/v2/spec/document"
)

// A hyphen is the minus operator, so `days_in-year = …` can never be an
// assignment. The user almost always meant `days_in_year`, and the
// diagnostic must say so instead of leaving the line silently as prose.
func TestHyphenatedAssignment(t *testing.T) {
	tests := []struct {
		name           string
		line           string
		wantOK         bool
		wantName       string
		wantSuggestion string
		wantCol        int // 1-indexed rune column where the name starts
		wantEndCol     int // 1-indexed, exclusive
	}{
		{"kebab tail", "days_in-year = 1 year in days", true, "days_in-year", "days_in_year", 1, 13},
		{"all kebab", "monthly-rent = $1500", true, "monthly-rent", "monthly_rent", 1, 13},
		{"leading indent", "  net-pay = 100 - 20", true, "net-pay", "net_pay", 3, 10},
		{"three parts", "cost-per-seat = 12", true, "cost-per-seat", "cost_per_seat", 1, 14},
		{"no spaces round equals", "net-pay=5", true, "net-pay", "net_pay", 1, 8},
		{"unicode name", "café-total = 5", true, "café-total", "café_total", 1, 11},

		// Not a hyphenated assignment target.
		{"plain name", "days_in_year = 365", false, "", "", 0, 0},
		{"hyphen only on the right", "x = a-b", false, "", "", 0, 0},
		{"comparison", "a-b == c", false, "", "", 0, 0},
		{"not-equal", "a-b != c", false, "", "", 0, 0},
		{"prose with spaces on the left", "top-quartile performance = good", false, "", "", 0, 0},
		{"prose with percent", "78% utilization = top-quartile performance per SPI benchmarks.", false, "", "", 0, 0},
		{"bullet", "- item = 5", false, "", "", 0, 0},
		{"leading hyphen", "-a = 5", false, "", "", 0, 0},
		{"trailing hyphen", "a- = 5", false, "", "", 0, 0},
		{"double hyphen", "a--b = 5", false, "", "", 0, 0},
		{"spaced minus", "a - b = 5", false, "", "", 0, 0},
		{"starts with digit", "1-a = 5", false, "", "", 0, 0},
		// Rewritten line still is not a calculation → stay quiet.
		{"prose right side", "x-ray = something you get at the dentist, mostly", false, "", "", 0, 0},
		{"no right side", "net-pay =", false, "", "", 0, 0},
		{"empty", "", false, "", "", 0, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := hyphenatedAssignment(tt.line)
			if ok != tt.wantOK {
				t.Fatalf("hyphenatedAssignment(%q) ok = %v, want %v (got %+v)", tt.line, ok, tt.wantOK, got)
			}
			if !ok {
				return
			}
			if got.Name != tt.wantName || got.Suggestion != tt.wantSuggestion {
				t.Errorf("name/suggestion = %q/%q, want %q/%q", got.Name, got.Suggestion, tt.wantName, tt.wantSuggestion)
			}
			if got.Column != tt.wantCol || got.EndColumn != tt.wantEndCol {
				t.Errorf("columns = %d..%d, want %d..%d", got.Column, got.EndColumn, tt.wantCol, tt.wantEndCol)
			}
		})
	}
}

func findDiag(diags []calcmarkDoc.Diagnostic, code string) *calcmarkDoc.Diagnostic {
	for i := range diags {
		if diags[i].Code == code {
			return &diags[i]
		}
	}
	return nil
}

func allBlockDiagnostics(doc *calcmarkDoc.Document) []calcmarkDoc.Diagnostic {
	var out []calcmarkDoc.Diagnostic
	for _, node := range doc.GetBlocks() {
		switch b := node.Block.(type) {
		case *calcmarkDoc.CalcBlock:
			out = append(out, b.Diagnostics()...)
		case *calcmarkDoc.TextBlock:
			out = append(out, b.Diagnostics()...)
		}
	}
	return out
}

// In a flat document the line falls through to prose. It must still carry a
// warning that names the fix and points at the name.
func TestEvaluate_HyphenatedNameOnProseLine_WarnsWithSuggestion(t *testing.T) {
	doc, err := calcmarkDoc.NewDocument("# Year\n\ndays_in-year = 1 year in days\n")
	if err != nil {
		t.Fatal(err)
	}
	_ = NewEvaluator().Evaluate(doc)

	d := findDiag(allBlockDiagnostics(doc), DiagHyphenatedName)
	if d == nil {
		t.Fatalf("expected a %s diagnostic, got %+v", DiagHyphenatedName, allBlockDiagnostics(doc))
	}
	if !strings.Contains(d.Message, `did you mean "days_in_year"?`) {
		t.Errorf("message should suggest the underscore name, got %q", d.Message)
	}
	if !strings.Contains(d.Message, "minus") {
		t.Errorf("message should say why: %q", d.Message)
	}
	if d.DocLine != 3 || d.Column != 1 || d.EndColumn != 13 {
		t.Errorf("position = line %d col %d..%d, want line 3 col 1..13", d.DocLine, d.Column, d.EndColumn)
	}
	if d.EndLine != 3 {
		t.Errorf("EndLine = %d, want 3 so the range stays on one line", d.EndLine)
	}
}

// The underscore spelling of the same line is a clean calculation.
func TestEvaluate_UnderscoreName_NoHyphenDiagnostic(t *testing.T) {
	doc, err := calcmarkDoc.NewDocument("days_in_year = 1 year in days\n")
	if err != nil {
		t.Fatal(err)
	}
	_ = NewEvaluator().Evaluate(doc)
	if d := findDiag(allBlockDiagnostics(doc), DiagHyphenatedName); d != nil {
		t.Errorf("unexpected diagnostic: %+v", d)
	}
}

// Ordinary hyphenated prose must not grow a warning.
func TestEvaluate_HyphenatedProse_NoDiagnostic(t *testing.T) {
	src := "78% utilization = top-quartile performance per SPI benchmarks.\nWe run a well-run, mid-market shop.\n"
	doc, err := calcmarkDoc.NewDocument(src)
	if err != nil {
		t.Fatal(err)
	}
	_ = NewEvaluator().Evaluate(doc)
	if d := findDiag(allBlockDiagnostics(doc), DiagHyphenatedName); d != nil {
		t.Errorf("unexpected diagnostic on prose: %+v", d)
	}
}
