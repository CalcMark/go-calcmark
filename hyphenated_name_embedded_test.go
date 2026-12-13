package calcmark

import (
	"strings"
	"testing"

	impldoc "github.com/CalcMark/go-calcmark/v2/impl/document"
	specDoc "github.com/CalcMark/go-calcmark/v2/spec/document"
)

// Inside a ```cm fence every line is calc, so a hyphenated assignment
// target is a parse error. The error must name the fix instead of
// "expected newline after statement".
func TestEmbedded_HyphenatedName_ParseErrorSuggestsUnderscore(t *testing.T) {
	src := "# Year\n\n```cm\nhours = 24\ndays_in-year = 1 year in days\n```\n"
	doc, err := NewDocumentEmbedded(src)
	if err != nil {
		t.Fatal(err)
	}
	_ = impldoc.NewEvaluator().Evaluate(doc)

	var got *specDoc.Diagnostic
	for _, node := range doc.GetBlocks() {
		cb, ok := node.Block.(*specDoc.CalcBlock)
		if !ok {
			continue
		}
		for _, d := range cb.Diagnostics() {
			if d.Code == impldoc.DiagHyphenatedName {
				got = &d
			}
		}
	}
	if got == nil {
		t.Fatalf("expected a %s diagnostic in the calc block", impldoc.DiagHyphenatedName)
	}
	if got.Severity != "error" {
		t.Errorf("severity = %q, want error (the line does not evaluate)", got.Severity)
	}
	if !strings.Contains(got.Message, `did you mean "days_in_year"?`) {
		t.Errorf("message = %q, want the underscore suggestion", got.Message)
	}
	if got.DocLine != 5 || got.Column != 1 || got.EndColumn != 13 {
		t.Errorf("position = line %d col %d..%d, want line 5 col 1..13", got.DocLine, got.Column, got.EndColumn)
	}
}
