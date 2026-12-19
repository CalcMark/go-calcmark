package document

import (
	"testing"

	"github.com/CalcMark/go-calcmark/v2/format/display"
	"github.com/CalcMark/go-calcmark/v2/spec/document"
)

// EvalExpression previews an expression against the document's variables
// and frontmatter, and leaves the variables as they were.
func TestEvalExpressionUsesDocumentScope(t *testing.T) {
	doc, err := document.NewDocument("---\nexchange:\n  USD_EUR: 0.5\n---\na = 20\nb = 100\nprice = $10\n")
	if err != nil {
		t.Fatal(err)
	}
	e := NewEvaluator()
	if err := e.Evaluate(doc); err != nil {
		t.Fatal(err)
	}

	got, err := e.EvalExpression(doc, "a as % of b")
	if err != nil || display.Format(got) != "20%" {
		t.Errorf("a as %% of b = %v, %v; want 20%%", got, err)
	}
	got, err = e.EvalExpression(doc, "price in EUR")
	if err != nil || display.Format(got) != "€5.00" {
		t.Errorf("price in EUR = %v, %v; want €5.00 (frontmatter rate)", got, err)
	}
	if _, err := e.EvalExpression(doc, "c = 3"); err == nil {
		t.Error("EvalExpression accepted an assignment")
	}
	if _, ok := e.GetEnvironment().Get("c"); ok {
		t.Error("EvalExpression changed the document's variables")
	}
}
