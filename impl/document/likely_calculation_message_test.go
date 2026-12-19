package document

import (
	"strings"
	"testing"

	"github.com/CalcMark/go-calcmark/v2/spec/document"
)

// likelyWarnings evaluates source and returns the diagnostics on lines that
// did not calculate (prose warnings and parse errors), keyed by document line.
func likelyWarnings(t *testing.T, source string) map[int]document.Diagnostic {
	t.Helper()
	doc, err := document.NewDocument(source)
	if err != nil {
		t.Fatalf("NewDocument: %v", err)
	}
	_ = NewEvaluator().Evaluate(doc)
	out := map[int]document.Diagnostic{}
	for _, node := range doc.GetBlocks() {
		var diags []document.Diagnostic
		switch b := node.Block.(type) {
		case *document.TextBlock:
			diags = b.Diagnostics()
		case *document.CalcBlock:
			diags = b.Diagnostics()
		}
		for _, d := range diags {
			out[d.DocLine] = d
		}
	}
	return out
}

// Every line that looks like an assignment but did not calculate says why
// in plain words, with a fix. Usability study D1 (HOME-04, SYS-13, BIZ-02,
// DAY-08, EDIT-12, STU-40/41/44).
func TestNotCalculatedLinesGetASpecificFix(t *testing.T) {
	cases := []struct {
		name, line string
		want       []string // all must appear in Message or Detailed
	}{
		{"multi-word name", "under budget = 4680 < 5000", []string{"spaces", "under_budget"}},
		{"three-word name", "total bill tip = 120 * 18%", []string{"spaces", "total_bill_tip"}},
		{"trailing note", "venue = $2400 deposit paid", []string{"deposit paid", "own line"}},
		{"ends with an operator", "b = 3 +", []string{"ends", "+"}},
		// "~1200" is an estimate (1200 as napkin); "~" must touch the value.
		{"tilde with a space", "travel = ~ 1200", []string{"right before", "travel = ~1200"}},
		{"approx sign", "travel = ≈1200", []string{"≈", "travel = ~1200"}},
		{"list item", "- rent = $1800", []string{"list", "rent = $1800"}},
		{"accented multi-word name", "café crème = 5 + 2", []string{"spaces", "café_crème"}},
		{"name starts with a digit", "2nd_quote = 500", []string{"start with a letter", "2nd_quote"}},
		{"hash note", "price = 100 # note", []string{"#", "own line"}},
		{"operators are not notes", "x = 5 +* 3", []string{"can't read it from \"* 3\""}},
		// WP-A1.1: lines that used to stay silent.
		{"plus in a name", "phone+internet = $145", []string{"letters, digits and _", "phone_internet"}},
		{"percent in a name", "B is what % cheaper = 1 - 80 / 100", []string{"letters, digits and _", "B_is_what_cheaper"}},
		{"keyword in a name", "cost per user = $1,200 / 40", []string{"spaces", "cost_per_user"}},
		{"tilde instead of =", "eating out ~ $250", []string{"~", "eating_out = ~$250"}},
		{"tilde on a percent", "tip ~ 15%", []string{"~", "tip = ~15%"}},
		{"at sign before a name", "@ lunch = $12", []string{"@", "lunch = $12"}},
		{"double equals", "x == 5", []string{"==", "x = 5"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ws := likelyWarnings(t, "Notes\n\n"+c.line+"\n")
			d, ok := ws[3]
			if !ok {
				t.Fatalf("no warning on line 3 for %q; got %v", c.line, ws)
			}
			text := d.Message + " " + d.Detailed
			for _, w := range c.want {
				if !strings.Contains(text, w) {
					t.Errorf("warning for %q = %q, want it to mention %q", c.line, text, w)
				}
			}
		})
	}
}

// Messages never cite the position inside the statement ("line 1,
// column 23"): editors show the warning on the document line already.
// Usability study STU-48, SYS-16, BIZ-24, EDIT-11.
func TestNotCalculatedMessagesHaveNoStatementPositions(t *testing.T) {
	src := "Intro.\n\nmore prose\n\n" +
		"catering = $35/person x 18 people\n" +
		"b = 3 +\n" +
		"mon = 2h 45m\n" +
		"x = 5 +* 3\n"
	for line, d := range likelyWarnings(t, src) {
		for _, bad := range []string{"line 1", "column", "parse error", "NEWLINE", "ASSIGN"} {
			if strings.Contains(d.Message, bad) {
				t.Errorf("doc line %d warning %q contains %q", line, d.Message, bad)
			}
		}
	}
}

// Ordinary prose stays quiet.
func TestProseGetsNoNotCalculatedWarning(t *testing.T) {
	for _, line := range []string{
		"We met at 3 to talk about the budget.",
		"- buy milk",
		"The plan is good = fine by me",
		"Q: what about rent?",
	} {
		if ws := likelyWarnings(t, "Notes\n\n"+line+"\n"); len(ws) != 0 {
			t.Errorf("prose %q got warnings %v", line, ws)
		}
	}
}
