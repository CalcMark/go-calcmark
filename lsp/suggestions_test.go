package lsp

import (
	"encoding/json"
	"strings"
	"testing"

	specDoc "github.com/CalcMark/go-calcmark/v2/spec/document"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

// suggestionDiags returns the LSP form of every suggestion in snap.
func suggestionDiags(t *testing.T, snap *DocumentSnapshot) []protocol.Diagnostic {
	t.Helper()
	var out []protocol.Diagnostic
	for _, d := range snap.Diagnostics {
		if d.Code == DiagSuggestion {
			out = append(out, toLSPDiagnostic(d))
		}
	}
	return out
}

// spec: B-SUGGEST-01
// A share written as a division is published as a hint with the
// rewrite, its range and the result it would show.
func TestSuggestion_ShareIsPublishedAsHint(t *testing.T) {
	s := NewServer()
	snap := s.evaluate("a = 20\nb = 100\nr = a / b\n")

	diags := suggestionDiags(t, snap)
	if len(diags) != 1 {
		t.Fatalf("want 1 suggestion, got %d: %+v", len(diags), snap.Diagnostics)
	}
	d := diags[0]
	if *d.Severity != protocol.DiagnosticSeverityHint {
		t.Errorf("severity = %v, want Hint", *d.Severity)
	}
	if d.Range.Start.Line != 2 || d.Range.Start.Character != 4 || d.Range.End.Character != 9 {
		t.Errorf("range = %+v, want line 2, 4..9", d.Range)
	}
	if !strings.HasPrefix(d.Message, "Showing a share as a percentage?") {
		t.Errorf("message = %q", d.Message)
	}

	raw, err := json.Marshal(d.Data)
	if err != nil {
		t.Fatal(err)
	}
	var data SuggestionData
	if err := json.Unmarshal(raw, &data); err != nil {
		t.Fatalf("data %s: %v", raw, err)
	}
	want := SuggestionData{Rule: "share_as_percent", Title: "Showing a share as a percentage?", Replacement: "a as % of b", Result: "20%"}
	if data != want {
		t.Errorf("data = %+v, want %+v", data, want)
	}
}

// spec: I-SUGGEST-01
// Suggestions are LSP-only: they never land on a block, so cm output and
// evaluation are unchanged.
func TestSuggestion_NotOnBlocks(t *testing.T) {
	s := NewServer()
	snap := s.evaluate("a = 20\nb = 100\nr = a / b\n")
	for _, node := range snap.Document.GetBlocks() {
		cb, ok := node.Block.(*specDoc.CalcBlock)
		if !ok {
			continue
		}
		for _, d := range cb.Diagnostics() {
			if d.Code == DiagSuggestion {
				t.Errorf("suggestion stored on block %s", node.ID)
			}
		}
	}
}

// A line that errors, a line below a frontmatter and a fenced line.
func TestSuggestion_Placement(t *testing.T) {
	s := NewServer()
	src := "---\nscale: 2\n---\na = 20\nb = 100\nr = a / b\nbad = a / nope\n\n```cm\nm = 90 minutes\nh = m / 60\n```\n"
	snap := s.evaluate(src)
	diags := suggestionDiags(t, snap)
	lines := map[protocol.UInteger]bool{}
	for _, d := range diags {
		lines[d.Range.Start.Line] = true
	}
	if !lines[5] || !lines[10] || len(diags) != 2 {
		t.Errorf("suggestions on lines %v, want 5 and 10 only", lines)
	}
}

// spec: B-SUGGEST-07
// The code action replaces only the expression.
func TestSuggestion_CodeActionRewritesExpression(t *testing.T) {
	s := NewServer()
	snap := s.evaluate("price = $80\ntip = price * 15 / 100\n")
	diags := suggestionDiags(t, snap)
	if len(diags) != 1 {
		t.Fatalf("want 1 suggestion, got %+v", snap.Diagnostics)
	}
	// The client echoes data back as JSON; mimic the round trip.
	raw, _ := json.Marshal(diags[0])
	var echoed protocol.Diagnostic
	_ = json.Unmarshal(raw, &echoed)

	const uri = "file:///tip.cm"
	actions := suggestionActions(uri, echoed)
	if len(actions) != 1 {
		t.Fatalf("want 1 action, got %d", len(actions))
	}
	a := actions[0]
	if a.Kind == nil || *a.Kind != protocol.CodeActionKindRefactorRewrite {
		t.Errorf("kind = %v, want refactor.rewrite", a.Kind)
	}
	edits := a.Edit.Changes[uri]
	if len(edits) != 1 || edits[0].NewText != "15% of price" || edits[0].Range != echoed.Range {
		t.Errorf("edits = %+v", edits)
	}
	if a.Title != "Taking a percentage of a value? Use 15% of price" {
		t.Errorf("title = %q", a.Title)
	}
}
