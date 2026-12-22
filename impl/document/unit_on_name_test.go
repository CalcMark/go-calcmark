package document

import (
	"strings"
	"testing"

	calcmarkDoc "github.com/CalcMark/go-calcmark/v2/spec/document"
)

// A unit written after a number makes a quantity ("15 days"), but after a
// name it doesn't: with n = 15, "n days" and "y CLP in GBP" silently became
// prose. The warning names the fix, "n * 1 days", and points at "n days".
func TestUnitOnPlainName(t *testing.T) {
	plain := map[string]bool{"n": true, "y": true, "nights": true}
	isPlain := func(name string) bool { return plain[name] }
	// CLP is not in the built-in currency table; the document's exchange
	// rates declare it.
	isDeclared := func(code string) bool { return code == "CLP" || code == "GBP" }

	tests := []struct {
		name           string
		line           string
		wantOK         bool
		wantText       string // the range the fix replaces
		wantSuggestion string
		wantCol        int // 1-indexed rune column
		wantEndCol     int // exclusive
	}{
		{"days", "n days", true, "n days", "n * 1 days", 1, 7},
		{"currency then convert", "y CLP in GBP", true, "y CLP", "y * 1 CLP", 1, 6},
		{"length then convert", "n km in mi", true, "n km", "n * 1 km", 1, 5},
		{"assignment", "stay = nights days", true, "nights days", "nights * 1 days", 8, 19},
		{"date plus", "today + n days", true, "n days", "n * 1 days", 9, 15},
		{"from today", "n days from today", true, "n days", "n * 1 days", 1, 7},
		{"singular unit", "n hour", true, "n hour", "n * 1 hour", 1, 7},
		{"months", "today + n months", true, "n months", "n * 1 months", 9, 17},
		{"weight", "n kg in lb", true, "n kg", "n * 1 kg", 1, 5},
		{"indented", "  n days", true, "n days", "n * 1 days", 3, 9},
		{"parenthesised name", "x = (n) days", true, "(n) days", "n * 1 days", 5, 13},
		{"dollar before name", "price = $n", true, "$n", "n * $1", 9, 11},
		{"euro before name", "€n in GBP", true, "€n", "n * €1", 1, 3},

		// Not this mistake.
		{"name not defined", "m days", false, "", "", 0, 0},
		{"number already has unit", "15 days", false, "", "", 0, 0},
		{"keyword in", "n in days", false, "", "", 0, 0},
		{"keyword as", "n as days", false, "", "", 0, 0},
		{"keyword per", "n per day", false, "", "", 0, 0},
		{"not a unit", "n apples are nice", false, "", "", 0, 0},
		{"prose after the unit", "nights days were long and the food was great", false, "", "", 0, 0},
		{"already multiplied", "n * 1 day", false, "", "", 0, 0},
		{"undeclared three capitals", "n API calls", false, "", "", 0, 0},
		{"undeclared code alone", "n XYZ", false, "", "", 0, 0},
		{"empty", "", false, "", "", 0, 0},
		{"dollar before undefined name", "costs $m", false, "", "", 0, 0},
		{"dollar amount", "costs $15", false, "", "", 0, 0},
		{"parenthesised then prose", "(n) days were long and the food was great", false, "", "", 0, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := unitOnPlainName(tt.line, isPlain, isDeclared)
			if ok != tt.wantOK {
				t.Fatalf("unitOnPlainName(%q) ok = %v, want %v (got %+v)", tt.line, ok, tt.wantOK, got)
			}
			if !ok {
				return
			}
			if got.Text != tt.wantText || got.Suggestion != tt.wantSuggestion {
				t.Errorf("text/suggestion = %q/%q, want %q/%q", got.Text, got.Suggestion, tt.wantText, tt.wantSuggestion)
			}
			if got.Column != tt.wantCol || got.EndColumn != tt.wantEndCol {
				t.Errorf("columns = %d..%d, want %d..%d", got.Column, got.EndColumn, tt.wantCol, tt.wantEndCol)
			}
		})
	}
}

// End to end: the line is prose, so the warning is what the user sees.
func TestEvaluate_UnitOnPlainName_WarnsWithSuggestion(t *testing.T) {
	src := "n = 30 / 2\n\ntoday + n days\n"
	doc, err := calcmarkDoc.NewDocument(src)
	if err != nil {
		t.Fatal(err)
	}
	_ = NewEvaluator().Evaluate(doc)

	d := findDiag(allBlockDiagnostics(doc), DiagUnitOnName)
	if d == nil {
		t.Fatalf("expected a %s diagnostic, got %+v", DiagUnitOnName, allBlockDiagnostics(doc))
	}
	if !strings.Contains(d.Message, `did you mean "n * 1 days"?`) {
		t.Errorf("message should suggest n * 1 days, got %q", d.Message)
	}
	if d.Severity != "warning" {
		t.Errorf("severity = %q, want warning", d.Severity)
	}
	if d.DocLine != 3 || d.EndLine != 3 || d.Column != 9 || d.EndColumn != 15 {
		t.Errorf("position = line %d..%d col %d..%d, want line 3 col 9..15", d.DocLine, d.EndLine, d.Column, d.EndColumn)
	}
}

// The reported case: a rate in frontmatter, a plain number, and a currency
// written after its name.
func TestEvaluate_CurrencyOnPlainName_Warns(t *testing.T) {
	src := "---\nexchange:\n  CLP_GBP: 0.00085\n---\nx = 32 CLP\ny = 32\nx in GBP\ny CLP in GBP\n"
	doc, err := calcmarkDoc.NewDocument(src)
	if err != nil {
		t.Fatal(err)
	}
	_ = NewEvaluator().Evaluate(doc)

	d := findDiag(allBlockDiagnostics(doc), DiagUnitOnName)
	if d == nil {
		t.Fatalf("expected a %s diagnostic, got %+v", DiagUnitOnName, allBlockDiagnostics(doc))
	}
	if !strings.Contains(d.Message, `did you mean "y * 1 CLP"?`) {
		t.Errorf("message = %q", d.Message)
	}
}

// A name that already holds a quantity is not a plain number, so a unit
// after it is something else (prose, or another mistake) and gets no fix.
func TestEvaluate_UnitAfterQuantityName_NoUnitOnNameWarning(t *testing.T) {
	doc, err := calcmarkDoc.NewDocument("d = 5 km\n\nd miles\n")
	if err != nil {
		t.Fatal(err)
	}
	_ = NewEvaluator().Evaluate(doc)
	if d := findDiag(allBlockDiagnostics(doc), DiagUnitOnName); d != nil {
		t.Errorf("unexpected %s diagnostic: %+v", DiagUnitOnName, d)
	}
}

// Applying the fix gives the value the user meant.
func TestUnitOnPlainName_SuggestionEvaluates(t *testing.T) {
	doc, err := calcmarkDoc.NewDocument("n = 30 / 2\nstay = n * 1 days\n")
	if err != nil {
		t.Fatal(err)
	}
	if err := NewEvaluator().Evaluate(doc); err != nil {
		t.Fatalf("fixed line should evaluate: %v", err)
	}
	if d := findDiag(allBlockDiagnostics(doc), DiagUnitOnName); d != nil {
		t.Errorf("fixed line still warns: %+v", d)
	}
}

// Inside a cm fence every line must calculate, so "n days" there is an
// error, and it should name the same fix as the prose warning instead of
// a generic parse error.
func TestEvaluate_UnitOnPlainName_InFenceIsErrorWithSuggestion(t *testing.T) {
	for _, src := range []string{
		"n = 15\n\n```cm\nx = n days\n```\n",
		"```cm\nn = 15\nx = n days\n```\n",
	} {
		doc, err := calcmarkDoc.NewDocument(src)
		if err != nil {
			t.Fatal(err)
		}
		_ = NewEvaluator().Evaluate(doc)
		d := findDiag(allBlockDiagnostics(doc), DiagUnitOnName)
		if d == nil {
			t.Fatalf("%q: expected a %s diagnostic, got %+v", src, DiagUnitOnName, allBlockDiagnostics(doc))
		}
		if d.Severity != "error" || !strings.Contains(d.Message, `did you mean "n * 1 days"?`) {
			t.Errorf("%q: severity/message = %q/%q", src, d.Severity, d.Message)
		}
		if d.Column != 5 || d.EndColumn != 11 {
			t.Errorf("%q: columns = %d..%d, want 5..11", src, d.Column, d.EndColumn)
		}
		if p := findDiag(allBlockDiagnostics(doc), "parse_error"); p != nil {
			t.Errorf("%q: the generic parse error should be replaced, got %+v", src, p)
		}
	}
}

// "$n" and "(n) days" get the same fix as "n days" on a prose line.
func TestEvaluate_SymbolAndParenOnPlainName_Warn(t *testing.T) {
	cases := map[string]string{
		"n = 15\n\nprice = $n\n":   `did you mean "n * $1"?`,
		"n = 15\n\nx = (n) days\n": `did you mean "n * 1 days"?`,
	}
	for src, want := range cases {
		doc, err := calcmarkDoc.NewDocument(src)
		if err != nil {
			t.Fatal(err)
		}
		_ = NewEvaluator().Evaluate(doc)
		d := findDiag(allBlockDiagnostics(doc), DiagUnitOnName)
		if d == nil || !strings.Contains(d.Message, want) {
			t.Errorf("%q: want a %s diagnostic containing %q, got %+v", src, DiagUnitOnName, want, allBlockDiagnostics(doc))
		}
	}
}
