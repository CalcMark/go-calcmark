package document

import (
	"slices"
	"testing"

	"github.com/CalcMark/go-calcmark/v2/spec/document"
)

// A code block in another language is a sample, so its lines never get the
// warnings that ordinary text lines get (go-calcmark#254 S1 to S4). Each
// case lists every diagnostic the document should have, in line order.
func TestCodeBlocksInOtherLanguagesHaveNoWarnings(t *testing.T) {
	type found struct {
		line int
		code string
	}
	// One line for each kind of text-line warning; n is a plain number.
	const lines = "x = 5 thanks for this\nmy-var = 5\nWeight: 5 kg\nn kg"
	const number = "n = 3\n\n"
	all := func(first int) []found {
		return []found{
			{first, DiagLikelyCalculation},
			{first + 1, DiagHyphenatedName},
			{first + 2, DiagLabelValue},
			{first + 3, DiagUnitOnName},
		}
	}
	tests := []struct {
		name, source string
		want         []found
	}{
		{"ordinary text", number + lines, all(3)},
		{"go fence", number + "```go\n" + lines + "\n```", nil},
		{"tilde fence", number + "~~~\n" + lines + "\n~~~", nil},
		{"fence with no language", number + "```\n" + lines + "\n```", nil},
		{"after blank lines in the fence", number + "```go\na := 1\n\n\n" + lines + "\n```", nil},
		{"cm fence shown as a sample", number + "````md\n```cm\n" + lines + "\n```\n````", nil},
		{"go fence not closed", number + "```go\n" + lines, nil},

		{"right after the fence", "```go\nx = 5 thanks for this\n```\ny = 5 thanks for this",
			[]found{{4, DiagLikelyCalculation}}},
		{"cm fence not closed", "```cm\nx = 5 thanks for this", []found{{2, DiagLikelyCalculation}}},
		{"calcmark fence not closed", "~~~calcmark\nx = 5 thanks for this", []found{{2, DiagLikelyCalculation}}},
		{"indented line", "    x = 5 thanks for this", []found{{1, DiagLikelyCalculation}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc, err := document.NewDocument(tt.source + "\n")
			if err != nil {
				t.Fatalf("NewDocument: %v", err)
			}
			evaluator := NewEvaluator()
			_ = evaluator.Evaluate(doc)

			var got []found
			for _, d := range allDiagnostics(doc) {
				got = append(got, found{d.DocLine, d.Code})
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("diagnostics = %v, want %v\n%s", got, tt.want, tt.source)
			}
			// The evaluator's own list feeds --strict and must agree.
			if n := len(evaluator.Diagnostics()); n != len(tt.want) {
				t.Errorf("evaluator reports %d warnings, want %d", n, len(tt.want))
			}
		})
	}
}

// Editing one block goes through a different path than a full evaluation.
func TestCodeBlockHasNoWarningsAfterAnEdit(t *testing.T) {
	doc, err := document.NewDocument("n = 3\n\n```go\nx = 5 thanks for this\n```\n")
	if err != nil {
		t.Fatalf("NewDocument: %v", err)
	}
	evaluator := NewEvaluator()
	_ = evaluator.Evaluate(doc)
	for _, node := range doc.GetBlocks() {
		_ = evaluator.EvaluateBlock(doc, node.ID)
	}
	if got := allDiagnostics(doc); len(got) != 0 {
		t.Errorf("diagnostics after an edit = %v, want none", got)
	}
}
