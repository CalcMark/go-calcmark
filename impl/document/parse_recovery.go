package document

import (
	"strings"
	"unicode/utf8"

	"github.com/CalcMark/go-calcmark/v2/impl/interpreter"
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
// fencedParseHint explains why a line inside a ```cm fence is an error:
// outside a fence the same line would quietly be prose.
const fencedParseHint = " (every line in a cm fence must be a calculation; move prose outside the fence)"

func recordParseErrors(block *document.CalcBlock, stmts []parser.Statement, lineOff int) error {
	var first error
	for _, s := range stmts {
		if s.Err == nil {
			continue
		}
		if first == nil {
			first = s.Err
		}
		if d, ok := hyphenatedNameParseError(block.Source(), s.Err.Line, lineOff); ok {
			block.AddDiagnostic(d)
			continue
		}
		msg, detailed := parseErrorMessage(block.Source(), s.Err)
		if block.IsFenced() {
			msg += fencedParseHint
		}
		block.AddDiagnostic(document.Diagnostic{
			Severity: "error",
			Code:     "parse_error",
			Message:  msg,
			Detailed: detailed,
			Line:     s.Err.Line,
			Column:   s.Err.Column,
			DocLine:  s.Err.Line + lineOff,
		})
	}
	return first
}

// parseErrorMessage words a calc-block parse error the way a reader needs
// it: the specific fix when one applies, never token names or positions.
func parseErrorMessage(source []string, err *parser.ParseError) (msg, detailed string) {
	if err.Line < 1 || err.Line > len(source) {
		return err.Message, ""
	}
	line := source[err.Line-1]
	trimmed := strings.TrimLeft(line, " \t")
	// Positions in the error count from the raw line; the wording works on
	// the trimmed text, so shift the column by the indent.
	shifted := &parser.ParseError{
		Message: err.Message,
		Line:    1,
		Column:  err.Column - utf8.RuneCountInString(line[:len(line)-len(trimmed)]),
	}
	return notCalculatedMessage(line, shifted)
}

// hyphenatedNameParseError replaces a generic parse error with the
// hyphenated-name explanation when the failing line assigns to a name like
// `days_in-year`. line is 1-indexed within the block.
func hyphenatedNameParseError(source []string, line, lineOff int) (document.Diagnostic, bool) {
	if line < 1 || line > len(source) {
		return document.Diagnostic{}, false
	}
	target, ok := hyphenatedAssignment(source[line-1])
	if !ok {
		return document.Diagnostic{}, false
	}
	msg, detailed := hyphenatedNameMessage(target)
	return document.Diagnostic{
		Severity:  "error",
		Code:      DiagHyphenatedName,
		Message:   msg,
		Detailed:  detailed,
		Line:      line,
		Column:    target.Column,
		EndColumn: target.EndColumn,
		DocLine:   line + lineOff,
		EndLine:   line + lineOff,
	}, true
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

// explainUnitOnName swaps the generic parse error on a calc-block line
// for the unit-on-name explanation when the line writes a unit on a
// plain-number name ("x = n days" in a cm fence). It runs during
// evaluation, so env already holds the lines above. line is 1-indexed
// within the block.
func explainUnitOnName(block *document.CalcBlock, line int, env *interpreter.Environment) {
	source := block.Source()
	if line < 1 || line > len(source) {
		return
	}
	pair, ok := unitOnPlainName(source[line-1], plainNumberIn(env), env.DeclaresCurrency)
	if !ok {
		return
	}
	msg, detailed := unitOnNameMessage(pair)
	diags := block.Diagnostics()
	for i, d := range diags {
		if d.Code != "parse_error" || d.Line != line {
			continue
		}
		diags[i] = document.Diagnostic{
			BlockID:   d.BlockID,
			Severity:  "error",
			Code:      DiagUnitOnName,
			Message:   msg,
			Detailed:  detailed,
			Line:      line,
			Column:    pair.Column,
			EndColumn: pair.EndColumn,
			DocLine:   d.DocLine,
			EndLine:   d.DocLine,
		}
	}
	block.SetDiagnostics(diags)
}
