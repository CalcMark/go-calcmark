package calcmark

import (
	"strings"
	"testing"

	impldoc "github.com/CalcMark/go-calcmark/v2/impl/document"
	specDoc "github.com/CalcMark/go-calcmark/v2/spec/document"
)

// A flat .cm document may mix bare calc lines with ```cm fences. The
// fence sees frontmatter and every calc above it, and nothing below.
const mixedFenceDoc = "---\nglobals:\n  g: 10\n---\n# Plan\n\ndays = 365\n\n```cm\nc = days + @globals.g\nb = later + 1\n\nhello there\n```\n\nlater = 5\n"

func evaluatedFence(t *testing.T, source string) *specDoc.CalcBlock {
	t.Helper()
	doc, err := specDoc.NewDocument(source)
	if err != nil {
		t.Fatalf("NewDocument: %v", err)
	}
	_ = impldoc.NewEvaluator().Evaluate(doc)
	for _, n := range doc.GetBlocks() {
		if cb, ok := n.Block.(*specDoc.CalcBlock); ok && cb.IsFenced() {
			return cb
		}
	}
	t.Fatal("no fenced calc block")
	return nil
}

func TestCMFence_SeesFrontmatterAndEarlierCalcs(t *testing.T) {
	cb := evaluatedFence(t, mixedFenceDoc)
	got := cb.Results()
	if len(got) == 0 || got[0] == nil || got[0].String() != "375" {
		t.Fatalf("c = days + @globals.g: got %v, want 375", got)
	}
}

func TestCMFence_DoesNotSeeLaterCalcs(t *testing.T) {
	cb := evaluatedFence(t, mixedFenceDoc)
	if !hasDiagnosticOnLine(cb, 2, `undefined variable "later"`) {
		t.Errorf("want undefined `later` on fence line 2, got %+v", cb.Diagnostics())
	}
}

func TestCMFence_ProseInsideIsAnError(t *testing.T) {
	cb := evaluatedFence(t, mixedFenceDoc)
	if !hasErrorOnLine(cb, 4) {
		t.Errorf("want an error on `hello there` (fence line 4), got %+v", cb.Diagnostics())
	}
	// The message names the rule, not just the parser's complaint.
	if !hasDiagnosticOnLine(cb, 4, "cm fence") {
		t.Errorf("want the error to explain the fence rule, got %+v", cb.Diagnostics())
	}
}

func TestCMFence_RenderedOutputHidesDelimiters(t *testing.T) {
	for _, format := range []string{"html", "md", "text"} {
		t.Run(format, func(t *testing.T) {
			out, _ := Convert(mixedFenceDoc, Options{Format: format})
			if strings.Contains(out, "```cm") {
				t.Errorf("output still shows the ```cm opener:\n%s", out)
			}
			if strings.Contains(out, "<pre><code></code></pre>") {
				t.Errorf("delimiters rendered as empty code blocks:\n%s", out)
			}
			if !strings.Contains(out, "375") {
				t.Errorf("fence result missing:\n%s", out)
			}
		})
	}
}

func hasDiagnosticOnLine(cb *specDoc.CalcBlock, line int, msg string) bool {
	for _, d := range cb.Diagnostics() {
		if d.Line == line && strings.Contains(d.Message, msg) {
			return true
		}
	}
	return false
}

func hasErrorOnLine(cb *specDoc.CalcBlock, line int) bool {
	for _, d := range cb.Diagnostics() {
		if d.Line == line && d.Severity == "error" {
			return true
		}
	}
	return false
}
