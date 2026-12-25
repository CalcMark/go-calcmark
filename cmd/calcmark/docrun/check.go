package docrun

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/CalcMark/go-calcmark/v2/lsp"
)

// Problem is one thing the language server would underline in a document.
type Problem struct {
	Line     int    `json:"line"`
	Column   int    `json:"column,omitempty"`
	Severity string `json:"severity"` // error, warning, hint or info
	Code     string `json:"code,omitempty"`
	Message  string `json:"message"`
	// Fix is the text that replaces the underlined part, when one is known.
	Fix string `json:"fix,omitempty"`
}

// Check returns the problems in s, in document order. It stops with an error
// when ctx ends.
func Check(ctx context.Context, s Source) ([]Problem, error) {
	diagnostics := lsp.DiagnoseContext(ctx, s.Text, s.Mode)
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("check stopped: %w", err)
	}
	problems := make([]Problem, 0, len(diagnostics))
	for _, d := range diagnostics {
		fix, _ := lsp.SuggestedFix(d)
		problems = append(problems, Problem{
			Line:     max(d.DocLine, 1),
			Column:   d.Column,
			Severity: strings.ToLower(d.Severity),
			Code:     d.Code,
			Message:  d.Message,
			Fix:      fix,
		})
	}
	sortProblems(problems)
	return problems, nil
}

// Count returns how many problems are errors and how many are warnings.
func Count(problems []Problem) (errors, warnings int) {
	for _, p := range problems {
		switch p.Severity {
		case "error":
			errors++
		case "warning":
			warnings++
		}
	}
	return errors, warnings
}

func sortProblems(problems []Problem) {
	slices.SortStableFunc(problems, func(a, b Problem) int {
		return cmp.Or(cmp.Compare(a.Line, b.Line), cmp.Compare(a.Column, b.Column))
	})
}
