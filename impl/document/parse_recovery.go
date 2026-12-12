package document

import (
	"github.com/CalcMark/go-calcmark/v2/spec/ast"
	"github.com/CalcMark/go-calcmark/v2/spec/document"
	"github.com/CalcMark/go-calcmark/v2/spec/parser"
)

// parsedNodes returns the statements that parsed, in order. These are
// what the semantic checker and interpreter see.
func parsedNodes(stmts []parser.Statement) []ast.Node {
	nodes := make([]ast.Node, 0, len(stmts))
	for _, s := range stmts {
		if s.Err == nil {
			nodes = append(nodes, s.Node)
		}
	}
	return nodes
}

// statementNodes returns one entry per statement, nil where the line did
// not parse, so the slice lines up index-for-index with Results().
func statementNodes(stmts []parser.Statement) []ast.Node {
	nodes := make([]ast.Node, len(stmts))
	for i, s := range stmts {
		nodes[i] = s.Node
	}
	return nodes
}

// recordParseErrors adds a parse_error diagnostic for every line that
// did not parse and returns the first such error (nil when all parsed).
func recordParseErrors(block *document.CalcBlock, stmts []parser.Statement, lineOff int) error {
	var first error
	for _, s := range stmts {
		if s.Err == nil {
			continue
		}
		if first == nil {
			first = s.Err
		}
		block.AddDiagnostic(document.Diagnostic{
			Severity: "error",
			Code:     "parse_error",
			Message:  s.Err.Message,
			Line:     s.Err.Line,
			Column:   s.Err.Column,
			DocLine:  s.Err.Line + lineOff,
		})
	}
	return first
}

// firstNonNil returns the first non-nil error, in priority order.
func firstNonNil(errs ...error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}
