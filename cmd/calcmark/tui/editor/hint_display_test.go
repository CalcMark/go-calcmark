package editor

import (
	"strings"
	"testing"

	"github.com/CalcMark/go-calcmark/v2/spec/document"
)

// A hint on a line that evaluated (the `per <word>` typo hint) must not
// hide the value: the TUI shows the value and the hint beside it, the way
// the LSP shows a hint under a squiggle.
func TestHintKeepsTheValue(t *testing.T) {
	doc, err := document.NewDocument("rate = 5 GB per dya\n")
	if err != nil {
		t.Fatal(err)
	}
	m := New(doc)
	results := m.GetLineResults()
	if len(results) == 0 {
		t.Fatal("no results")
	}
	lr := results[0]
	if lr.Value == "" {
		t.Fatalf("value hidden by the hint: %+v", lr)
	}
	if lr.Error != "" {
		t.Errorf("a hint shown as an error: %q", lr.Error)
	}
	if !strings.Contains(lr.Note, "day") {
		t.Errorf("note = %q, want the hint suggesting day", lr.Note)
	}
}

// Moles evaluate in the TUI like any unit.
func TestMolesEvaluateInTheTUI(t *testing.T) {
	doc, err := document.NewDocument("n = 2 mol\natoms = n * AVOGADRO\n")
	if err != nil {
		t.Fatal(err)
	}
	m := New(doc)
	for _, lr := range m.GetLineResults() {
		if lr.Error != "" || lr.Value == "" {
			t.Errorf("line %d %q: value %q error %q", lr.LineNum, lr.Source, lr.Value, lr.Error)
		}
	}
}
