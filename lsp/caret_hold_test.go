package lsp

import (
	"testing"

	"github.com/tliron/glsp"

	specDoc "github.com/CalcMark/go-calcmark/v2/spec/document"
)

// The editor tells the server which line holds the caret
// (calcmark/activeLine). While the caret is on an unfinished assignment
// it stays in its calc block; once the caret leaves and it still does
// not parse, it is text (Dylan, 2026-12-12).

const caretHoldSource = "distance = 100 km\nspeed = 5 miles\ntime = number(distance / speed\n"

func blockKinds(snap *DocumentSnapshot) []specDoc.BlockType {
	var kinds []specDoc.BlockType
	for _, node := range snap.Document.GetBlocks() {
		kinds = append(kinds, node.Block.Type())
	}
	return kinds
}

func TestEvaluateEditing_HoldsOnlyTheCaretLine(t *testing.T) {
	s := NewServer()
	if got := blockKinds(s.evaluateEditing(caretHoldSource, 2)); len(got) != 1 {
		t.Errorf("caret on the line: kinds = %v, want one calc block", got)
	}
	if got := blockKinds(s.evaluateEditing(caretHoldSource, 0)); len(got) != 2 || got[1] != specDoc.BlockText {
		t.Errorf("caret elsewhere: kinds = %v, want calc + text", got)
	}
	if got := blockKinds(s.evaluate(caretHoldSource)); len(got) != 2 || got[1] != specDoc.BlockText {
		t.Errorf("no caret: kinds = %v, want calc + text", got)
	}
}

// Leaving a held line that still has a parse error needs a fresh
// evaluation so it can turn into text; leaving any other line does not.
func TestCaretLeavingNeedsReevaluation(t *testing.T) {
	s := NewServer()
	held := s.evaluateEditing(caretHoldSource, 2)
	if !caretLeaveNeedsReevaluation(held, 2, 0) {
		t.Error("leaving the held, unparseable line should re-evaluate")
	}
	if caretLeaveNeedsReevaluation(held, 0, 1) {
		t.Error("moving between clean lines should not re-evaluate")
	}
	if caretLeaveNeedsReevaluation(held, 2, 2) {
		t.Error("staying on the line should not re-evaluate")
	}
	if caretLeaveNeedsReevaluation(nil, 2, 0) {
		t.Error("no snapshot yet: nothing to re-evaluate")
	}
}

func TestDocumentStateEditingLineDefaultsToNone(t *testing.T) {
	ds := &documentState{}
	if got := ds.editingLine(); got != -1 {
		t.Errorf("editingLine() = %d, want -1 before any calcmark/activeLine", got)
	}
	ds.setCaretLine(4)
	if got := ds.editingLine(); got != 4 {
		t.Errorf("editingLine() = %d, want 4", got)
	}
}

// calcmark/activeLine dispatches through the wrapping handler and records
// the caret line on the document.
func TestInterceptingHandler_ActiveLineRecordsCaret(t *testing.T) {
	h, uri := newServerWithDoc(t, "price = 100\ntax = price * 0.1")
	ctx := &glsp.Context{
		Method: "calcmark/activeLine",
		Params: mustMarshal(t, ActiveLineParams{URI: uri, Line: 1}),
		Notify: func(string, any) {},
	}
	_, validMethod, validParams, err := h.Handle(ctx)
	if !validMethod || !validParams || err != nil {
		t.Fatalf("Handle: validMethod=%v validParams=%v err=%v", validMethod, validParams, err)
	}
	if got := h.server.getDocument(uri).editingLine(); got != 1 {
		t.Errorf("editingLine = %d, want 1", got)
	}
}
