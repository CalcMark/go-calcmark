package document

import (
	"testing"

	"github.com/CalcMark/go-calcmark/v2/spec/document"
)

// "100 MB per fortnight" still evaluates (to a ratio per fortnight), but the
// block carries a hint so the editor can say a time rate was probably meant.
func TestPerNonTimeUnitHintReachesBlock(t *testing.T) {
	doc, err := document.NewDocument("x = 100 MB per fortnight\n")
	if err != nil {
		t.Fatalf("NewDocument: %v", err)
	}
	if err := NewEvaluator().Evaluate(doc); err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	cb := doc.GetBlocks()[0].Block.(*document.CalcBlock)
	if got := cb.Results()[0].String(); got != "100 MB/fortnight" {
		t.Errorf("result = %q, want 100 MB/fortnight", got)
	}
	var found *document.Diagnostic
	for _, d := range cb.Diagnostics() {
		if d.Code == "per_non_time_unit" {
			found = &d
		}
	}
	if found == nil {
		t.Fatalf("no per_non_time_unit hint in %+v", cb.Diagnostics())
	}
	if found.Severity != "hint" {
		t.Errorf("severity = %q, want hint", found.Severity)
	}
	if cb.Error() != nil {
		t.Errorf("a hint must not fail the block: %v", cb.Error())
	}
}

// A word that is plainly not a time unit gets no hint.
func TestPerCustomUnitHasNoHint(t *testing.T) {
	doc, err := document.NewDocument("seats = 8 people per table\n")
	if err != nil {
		t.Fatalf("NewDocument: %v", err)
	}
	if err := NewEvaluator().Evaluate(doc); err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	cb := doc.GetBlocks()[0].Block.(*document.CalcBlock)
	if diags := cb.Diagnostics(); len(diags) != 0 {
		t.Errorf("unexpected diagnostics: %+v", diags)
	}
}
