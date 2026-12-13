package document

import (
	"testing"

	"github.com/CalcMark/go-calcmark/v2/spec/document"
)

// Reproduces the calcmark.app report of 2026-12-12: typing `100` on a new
// line above a calc block showed `→ 100`, but the moment a `/` followed
// (`100 /`, the user still typing) every other line in the block lost its
// value, because one parse error aborted the whole block. A parse error
// must now cost only its own line; the clean lines keep evaluating, in
// both the Evaluate and the two-pass EvaluateBlock paths.

const halfTypedDivision = "100 /\n\na = 22\nf = a\nf * 2\nb = 1 square foot\n"

func TestParseRecovery_CleanLinesKeepTheirValues(t *testing.T) {
	cb := evaluateSingleBlock(t, halfTypedDivision)
	assertHalfTypedBlock(t, cb)
}

func TestParseRecovery_EvaluateBlockPath(t *testing.T) {
	doc, err := document.NewDocument(halfTypedDivision)
	if err != nil {
		t.Fatalf("NewDocument: %v", err)
	}
	var id string
	var cb *document.CalcBlock
	for _, node := range doc.GetBlocks() {
		if c, ok := node.Block.(*document.CalcBlock); ok {
			id, cb = node.ID, c
		}
	}
	_ = NewEvaluator().EvaluateBlock(doc, id)
	assertHalfTypedBlock(t, cb)
}

func assertHalfTypedBlock(t *testing.T, cb *document.CalcBlock) {
	t.Helper()
	results := cb.Results()
	// One slot per non-blank line, so editors can map results to lines.
	if len(results) != 5 {
		t.Fatalf("len(Results()) = %d, want 5 (one per non-blank line): %v", len(results), results)
	}
	if results[0] != nil {
		t.Errorf("`100 /` should have no value, got %v", results[0])
	}
	want := []string{"", "22", "22", "44", "1 square foot"}
	for i := 1; i < len(want); i++ {
		if results[i] == nil {
			t.Errorf("line %d lost its value because of the parse error on line 1", i+1)
			continue
		}
		if got := results[i].String(); got != want[i] {
			t.Errorf("results[%d] = %q, want %q", i, got, want[i])
		}
	}

	var parseErrs []document.Diagnostic
	for _, d := range cb.Diagnostics() {
		if d.Code == "parse_error" {
			parseErrs = append(parseErrs, d)
		}
	}
	if len(parseErrs) != 1 || parseErrs[0].Line != 1 {
		t.Errorf("want exactly one parse_error on line 1, got %+v", parseErrs)
	}
	if cb.Error() == nil {
		t.Error("block should still report an error so callers know it is incomplete")
	}
}

func TestParseRecovery_LaterBlocksSeeVariablesFromTheBrokenBlock(t *testing.T) {
	doc, err := document.NewDocument("x = 5\n100 /\n\nSome prose.\n\nz = x + 1\n")
	if err != nil {
		t.Fatalf("NewDocument: %v", err)
	}
	_ = NewEvaluator().Evaluate(doc)
	var last *document.CalcBlock
	for _, node := range doc.GetBlocks() {
		if cb, ok := node.Block.(*document.CalcBlock); ok {
			last = cb
		}
	}
	res := last.Results()
	if len(res) != 1 || res[0] == nil || res[0].String() != "6" {
		t.Fatalf("`z = x + 1` should be 6 even though the block defining x has a broken line; got %v (diags %+v)", res, last.Diagnostics())
	}
}

func TestParseRecovery_FrontmatterScaleStillAppliesToCleanLines(t *testing.T) {
	// The user's doc scales Area by 2.5. With a broken line in the block,
	// `b = 1 square foot` dropped to the unscaled `1 sq ft`.
	src := "---\nscale:\n  factor: 2.5\n  unit_categories: [Area]\n---\n100 /\nb = 1 square foot\n"
	doc, err := document.NewDocument(src)
	if err != nil {
		t.Fatalf("NewDocument: %v", err)
	}
	_ = NewEvaluator().Evaluate(doc)
	for _, node := range doc.GetBlocks() {
		cb, ok := node.Block.(*document.CalcBlock)
		if !ok {
			continue
		}
		res := cb.Results()
		if len(res) != 2 || res[1] == nil {
			t.Fatalf("want 2 results with b set, got %v", res)
		}
		if got := res[1].String(); got != "2.5 square foot" {
			t.Errorf("b = %q, want the scaled 2.5 square foot", got)
		}
		return
	}
	t.Fatal("no calc block")
}

// A half-typed assignment (`time = number(distance / speed`, the user
// still wrapping names in number()) stays in the calc block with a
// parse_error on its own line; the lines above keep their values and no
// "looks like a calculation" warning is needed because it is not text.
func TestParseRecovery_HalfTypedAssignmentStaysInBlock(t *testing.T) {
	doc, err := document.NewDocumentEditing("distance = 100 km\nspeed = 5 miles\ntime = number(distance / speed\n", 2)
	if err != nil {
		t.Fatalf("NewDocumentEditing: %v", err)
	}
	_ = NewEvaluator().Evaluate(doc)
	if len(doc.GetBlocks()) != 1 {
		t.Fatalf("want one block while editing, got %d", len(doc.GetBlocks()))
	}
	cb := doc.GetBlocks()[0].Block.(*document.CalcBlock)
	results := cb.Results()
	if len(results) != 3 {
		t.Fatalf("len(Results()) = %d, want 3: %v", len(results), results)
	}
	if results[0] == nil || results[1] == nil {
		t.Fatalf("clean lines lost their values: %v", results)
	}
	if results[2] != nil {
		t.Errorf("half-typed line should have no value, got %v", results[2])
	}
	var parseErrLines []int
	for _, d := range cb.Diagnostics() {
		if d.Code == "parse_error" {
			parseErrLines = append(parseErrLines, d.Line)
		}
	}
	if len(parseErrLines) != 1 || parseErrLines[0] != 3 {
		t.Errorf("want one parse_error on line 3, got lines %v", parseErrLines)
	}
}
