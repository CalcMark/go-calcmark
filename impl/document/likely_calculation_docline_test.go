package document

import (
	"testing"

	"github.com/CalcMark/go-calcmark/v2/spec/document"
)

// The LIKELY_CALCULATION warning on a text block must carry the
// document line it is about. It used to leave DocLine at 0, which the
// LSP clamps to the first line of the document, so the squiggle landed
// far from the line the user was typing.
func TestLikelyCalculationWarningCarriesDocLine(t *testing.T) {
	source := "Intro paragraph.\n\nx = 5 +* 3\n"
	doc, err := document.NewDocument(source)
	if err != nil {
		t.Fatalf("NewDocument: %v", err)
	}
	_ = NewEvaluator().Evaluate(doc)

	var found bool
	for _, node := range doc.GetBlocks() {
		tb, ok := node.Block.(*document.TextBlock)
		if !ok {
			continue
		}
		for _, d := range tb.Diagnostics() {
			if d.Code != DiagLikelyCalculation {
				continue
			}
			found = true
			if d.DocLine != 3 {
				t.Errorf("DocLine = %d, want 3 (the `x = 5 +* 3` line)", d.DocLine)
			}
		}
	}
	if !found {
		t.Fatal("expected a LIKELY_CALCULATION warning on `x = 5 +* 3`")
	}
}
