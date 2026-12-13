package document

import (
	"strings"
	"testing"

	"github.com/CalcMark/go-calcmark/v2/spec/document"
)

// With a variable called x, "3 x 4" still multiplies, but an info note on
// the line says so and suggests "*".
func TestLetterXMultiplyNotesAVariableNamedX(t *testing.T) {
	doc, err := document.NewDocument("x = 2\ny = 3 x 4\n")
	if err != nil {
		t.Fatal(err)
	}
	if err := NewEvaluator().Evaluate(doc); err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	var found bool
	for _, d := range infoDiagnostics(t, doc) {
		if strings.Contains(d.Message, "multiply") && strings.Contains(d.Message, "*") && d.DocLine == 2 {
			found = true
		}
	}
	if !found {
		t.Errorf("want an info note on line 2 that x means multiply; got %v", infoDiagnostics(t, doc))
	}
}

// Without a variable called x there is nothing to point out.
func TestLetterXMultiplyWithoutVariableHasNoNote(t *testing.T) {
	doc, err := document.NewDocument("y = 3 x 4\n")
	if err != nil {
		t.Fatal(err)
	}
	_ = NewEvaluator().Evaluate(doc)
	if ds := infoDiagnostics(t, doc); len(ds) != 0 {
		t.Errorf("want no notes, got %v", ds)
	}
}
