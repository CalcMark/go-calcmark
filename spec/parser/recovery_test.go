package parser

import (
	"testing"

	"github.com/CalcMark/go-calcmark/v2/spec/ast"
)

// ParseStatements recovers from a parse error at the end of the failing
// line, so one half-typed line (a trailing `/` while the user is still
// typing) does not take every other statement in the block down with it.

func TestParseStatements_TrailingOperatorDoesNotSwallowLaterLines(t *testing.T) {
	src := "100 /\n\na = 22\nf = a\nf * 2.843\n"

	stmts, err := ParseStatements(src)
	if err != nil {
		t.Fatalf("ParseStatements returned a fatal error: %v", err)
	}
	if len(stmts) != 4 {
		t.Fatalf("got %d statements, want 4 (one per non-blank line): %+v", len(stmts), stmts)
	}

	first := stmts[0]
	if first.Err == nil || first.Node != nil {
		t.Fatalf("line 1 `100 /` should be a parse error with no node, got %+v", first)
	}
	if first.Line != 1 || first.Err.Line != 1 {
		t.Errorf("parse error should be attributed to line 1, got statement line %d, error line %d", first.Line, first.Err.Line)
	}

	wantLines := []int{3, 4, 5}
	for i, s := range stmts[1:] {
		if s.Err != nil {
			t.Errorf("line %d should parse cleanly, got %v", wantLines[i], s.Err)
		}
		if s.Node == nil {
			t.Errorf("line %d should produce a node", wantLines[i])
		}
		if s.Line != wantLines[i] {
			t.Errorf("statement %d line = %d, want %d", i+1, s.Line, wantLines[i])
		}
	}
	if a, ok := stmts[1].Node.(*ast.Assignment); !ok || a.Name != "a" {
		t.Errorf("line 3 should be the assignment to a, got %#v", stmts[1].Node)
	}
}

func TestParseStatements_ErrorInMiddleLine(t *testing.T) {
	stmts, err := ParseStatements("a = 1\nb = 2 *\nc = 3\n")
	if err != nil {
		t.Fatalf("fatal error: %v", err)
	}
	if len(stmts) != 3 {
		t.Fatalf("got %d statements, want 3: %+v", len(stmts), stmts)
	}
	for i, wantErr := range []bool{false, true, false} {
		if (stmts[i].Err != nil) != wantErr {
			t.Errorf("statement %d: err = %v, want error = %v", i+1, stmts[i].Err, wantErr)
		}
	}
}

func TestParseStatements_TrailingGarbageOnLineIsOneError(t *testing.T) {
	// "expected newline after statement" must also resync at the line end.
	stmts, err := ParseStatements("a = 1 2 3\nb = 4\n")
	if err != nil {
		t.Fatalf("fatal error: %v", err)
	}
	if len(stmts) != 2 || stmts[0].Err == nil || stmts[1].Err != nil {
		t.Fatalf("want [error, ok], got %+v", stmts)
	}
}

func TestParseStatements_MatchesParseOnValidSource(t *testing.T) {
	src := "x = 2\ny = x * 3\nx + y\n"
	want, err := Parse(src)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	got, err := ParseStatements(src)
	if err != nil {
		t.Fatalf("ParseStatements: %v", err)
	}
	if len(got) != len(want) {
		t.Fatalf("len = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i].Err != nil || got[i].Node.String() != want[i].String() {
			t.Errorf("statement %d = %v (err %v), want %v", i, got[i].Node, got[i].Err, want[i])
		}
	}
}

func TestParse_StillFailsWholeSourceOnError(t *testing.T) {
	// Parse keeps its strict contract for existing callers.
	if _, err := Parse("100 /\na = 1\n"); err == nil {
		t.Fatal("Parse should still reject a source with a parse error")
	}
}
