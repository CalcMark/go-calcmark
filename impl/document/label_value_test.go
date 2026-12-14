package document

import (
	"regexp"
	"strings"
	"testing"

	calcmarkDoc "github.com/CalcMark/go-calcmark/v2/spec/document"
	"github.com/CalcMark/go-calcmark/v2/spec/parser"
)

// People who don't know the syntax write a label and a value the way they
// would in a note: "Rent: $1,200". The line is prose, so nothing adds up and
// nothing says why. UI fix plan A1: name the fix in a "did you mean" that
// an editor can apply.
func TestLabelValue(t *testing.T) {
	tests := []struct {
		name, line, wantText, wantSuggestion string
		wantCol, wantEndCol                  int
	}{
		{"colon money", "Rent: $1,200", "Rent: $1,200", "Rent = $1,200", 1, 13},
		{"space money", "rent $1,200", "rent $1,200", "rent = $1,200", 1, 12},
		{"colon quantity", "distance: 12 km", "distance: 12 km", "distance = 12 km", 1, 16},
		{"duration", "trip 3 days", "trip 3 days", "trip = 3 days", 1, 12},
		{"currency code", "budget: 500 EUR", "budget: 500 EUR", "budget = 500 EUR", 1, 16},
		{"indent kept out of the range", "  fee: €40", "fee: €40", "fee = €40", 3, 11},
		{"trailing space", "rent: $5  ", "rent: $5", "rent = $5", 1, 9},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := labelValue(tt.line)
			if !ok {
				t.Fatalf("labelValue(%q) not found", tt.line)
			}
			if got.Text != tt.wantText || got.Suggestion != tt.wantSuggestion {
				t.Errorf("text/suggestion = %q/%q, want %q/%q", got.Text, got.Suggestion, tt.wantText, tt.wantSuggestion)
			}
			if got.Column != tt.wantCol || got.EndColumn != tt.wantEndCol {
				t.Errorf("columns = %d..%d, want %d..%d", got.Column, got.EndColumn, tt.wantCol, tt.wantEndCol)
			}
			if _, err := parser.Parse(got.Suggestion + "\n"); err != nil {
				t.Errorf("suggestion %q does not parse: %v", got.Suggestion, err)
			}
		})
	}
}

// Labels with a bare number, several words or a value that is more than
// one amount are ordinary notes and stay quiet.
func TestLabelValue_ProseStaysQuiet(t *testing.T) {
	for _, line := range []string{
		"Room 101",
		"rent 1200",
		"Year: 2026",
		"We met 3 times",
		"Chapter 3",
		"Q: what about rent?",
		"Price: $5 each",
		"Step 2: 5 minutes",
		"# Budget $500",
		"- rent $1,200",
		"rent = $1,200",
		"in 5 days",
		"Ratio: 3:2",
		"total: rent + food",
		"",
	} {
		if got, ok := labelValue(line); ok {
			t.Errorf("labelValue(%q) = %+v, want no match", line, got)
		}
	}
}

// End to end: the warning sits on the label and value, and its message
// ends in a did-you-mean whose first quoted text is what to replace.
func TestEvaluate_LabelValueLine_WarnsWithSuggestion(t *testing.T) {
	doc, err := calcmarkDoc.NewDocument("# Budget\n\nRent: $1,200\n")
	if err != nil {
		t.Fatal(err)
	}
	_ = NewEvaluator().Evaluate(doc)

	d := findDiag(allBlockDiagnostics(doc), DiagLabelValue)
	if d == nil {
		t.Fatalf("expected a %s diagnostic, got %+v", DiagLabelValue, allBlockDiagnostics(doc))
	}
	if !strings.HasSuffix(d.Message, `did you mean "Rent = $1,200"?`) {
		t.Errorf("message should end with the suggestion, got %q", d.Message)
	}
	if !strings.HasPrefix(d.Message, `"Rent: $1,200"`) {
		t.Errorf("message should quote the line first, got %q", d.Message)
	}
	if !strings.Contains(d.Detailed, "=") {
		t.Errorf("detail should say a value needs =, got %q", d.Detailed)
	}
	if d.Severity != "warning" || d.DocLine != 3 || d.Column != 1 || d.EndColumn != 13 || d.EndLine != 3 {
		t.Errorf("diag = %+v, want a warning on line 3 col 1..13", d)
	}
}

var firstQuoted = regexp.MustCompile(`"([^"]+)"`)
var didYouMean = regexp.MustCompile(`did you mean "([^"]+)"\?$`)

// Every warning that offers a single "did you mean" must be fixable by
// swapping the first quoted text on the line for the suggestion: editors
// apply the fix that way. The fixed line must then calculate.
func TestDidYouMeanWarningsAreTextSwaps(t *testing.T) {
	for _, line := range []string{
		"Rent: $1,200",
		"under budget = 4680 < 5000",
		"total bill tip = 120 * 18%",
		"days_in-year = 1 year in days",
	} {
		t.Run(line, func(t *testing.T) {
			doc, err := calcmarkDoc.NewDocument("Notes\n\n" + line + "\n")
			if err != nil {
				t.Fatal(err)
			}
			_ = NewEvaluator().Evaluate(doc)
			var msg string
			for _, d := range allBlockDiagnostics(doc) {
				if d.DocLine == 3 {
					msg = d.Message
				}
			}
			s := didYouMean.FindStringSubmatch(msg)
			w := firstQuoted.FindStringSubmatch(msg)
			if s == nil || w == nil {
				t.Fatalf("message %q has no single did-you-mean", msg)
			}
			if !strings.Contains(line, w[1]) {
				t.Fatalf("first quoted %q is not on the line %q", w[1], line)
			}
			fixed := strings.Replace(line, w[1], s[1], 1)
			if _, err := parser.Parse(fixed + "\n"); err != nil {
				t.Errorf("fixed line %q does not parse: %v", fixed, err)
			}
		})
	}
}
