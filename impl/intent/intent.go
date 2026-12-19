// Package intent spots calc lines that compute what the writer most
// likely meant in a roundabout way, such as a share written as a
// division ("a / b" showing 0.2), and proposes the clearer form the
// language already has ("a as % of b" showing 20%).
//
// A suggestion never changes what a document computes. Every rewrite is
// evaluated before it is offered, and offered only when it agrees with
// the original line.
package intent

import (
	"strings"
	"unicode/utf8"

	"github.com/CalcMark/go-calcmark/v2/spec/ast"
	"github.com/CalcMark/go-calcmark/v2/spec/parser"
	"github.com/CalcMark/go-calcmark/v2/spec/types"
)

// Rule IDs, sent to editors so they can tell suggestions apart.
const (
	RuleShareAsPercent = "share_as_percent"
	RuleShareTimes100  = "share_times_100"
	RulePercentOfValue = "percent_of_value"
	RuleUnitStep       = "unit_step"
)

// EvalFunc evaluates one expression in the scope of the line being
// checked and returns its value.
type EvalFunc func(expr string) (types.Type, error)

// Suggestion is one proposed rewrite of a line's expression.
type Suggestion struct {
	Rule   string
	Title  string     // the question shown to the writer
	From   int        // byte offset in the line where the expression starts
	To     int        // byte offset just past the expression
	Text   string     // the replacement expression
	Result types.Type // what the rewrite evaluates to
	line   string
}

// Apply returns line with the expression replaced by the suggestion.
func (s Suggestion) Apply(line string) string {
	return line[:s.From] + s.Text + line[s.To:]
}

// StartColumn is the 1-based rune column where the expression starts.
func (s Suggestion) StartColumn() int {
	return utf8.RuneCountInString(s.line[:s.From]) + 1
}

// EndColumn is the 1-based rune column just past the expression.
func (s Suggestion) EndColumn() int {
	return utf8.RuneCountInString(s.line[:s.To]) + 1
}

// rule proposes a rewrite for expr, an expression node whose source is
// src. It returns the replacement text and checks the rewrite's value
// against the original's with agrees.
type rule struct {
	id      string
	title   string
	propose func(expr ast.Node, src string, eval EvalFunc) (text string, agrees func(orig, rewrite types.Type) bool, ok bool)
}

// rules are tried in order; the first that matches and evaluates wins.
var rules = []rule{
	{RuleShareTimes100, "Showing a share as a percentage?", shareTimes100},
	{RulePercentOfValue, "Taking a percentage of a value?", percentOfValue},
	{RuleUnitStep, "Changing the unit?", unitStep},
	{RuleShareAsPercent, "Showing a share as a percentage?", shareAsPercent},
}

// Find returns the first suggestion for line, a single calc line such as
// "r = a / b" or "a / b". eval evaluates an expression in the line's scope.
func Find(line string, eval EvalFunc) (Suggestion, bool) {
	// Every rule starts from a division; skip the parse for other lines.
	if !strings.Contains(line, "/") {
		return Suggestion{}, false
	}
	from, to, ok := expressionSpan(line)
	if !ok {
		return Suggestion{}, false
	}
	// Parse the expression on its own so node ranges index into src.
	src := line[from:to]
	nodes, err := parser.Parse(src + "\n")
	if err != nil || len(nodes) != 1 {
		return Suggestion{}, false
	}
	expr := nodes[0]
	orig, err := eval(src)
	if err != nil || orig == nil {
		return Suggestion{}, false
	}
	for _, r := range rules {
		text, agrees, ok := r.propose(expr, src, eval)
		if !ok {
			continue
		}
		rewritten, err := eval(text)
		if err != nil || rewritten == nil || !agrees(orig, rewritten) {
			continue
		}
		return Suggestion{
			Rule: r.id, Title: r.title,
			From: from, To: to, Text: text,
			Result: rewritten, line: line,
		}, true
	}
	return Suggestion{}, false
}

// expressionSpan parses line and returns the byte span of its value:
// after "name =" for an assignment, else the whole trimmed line.
func expressionSpan(line string) (int, int, bool) {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return 0, 0, false
	}
	nodes, err := parser.Parse(trimmed + "\n")
	if err != nil || len(nodes) != 1 {
		return 0, 0, false
	}
	from := strings.Index(line, trimmed)
	to := from + len(trimmed)
	if _, ok := nodes[0].(*ast.Assignment); !ok {
		return from, to, true
	}
	eq := strings.Index(line[from:to], "=")
	if eq < 0 {
		return 0, 0, false
	}
	from += eq + 1
	for from < to && (line[from] == ' ' || line[from] == '\t') {
		from++
	}
	return from, to, from < to
}

// operand returns node's source text within src, in parentheses when it
// is itself an operation so the rewrite keeps its grouping.
func operand(node ast.Node, src string) (string, bool) {
	r := node.GetRange()
	if r == nil || r.Start.Line != 1 || r.End.Line != 1 {
		return "", false
	}
	start, end := r.Start.Column-1, r.End.Column-1
	if start < 0 || end > len(src) || start >= end {
		return "", false
	}
	text := src[start:end]
	switch node.(type) {
	case *ast.BinaryOp, *ast.UnaryOp:
		return "(" + text + ")", true
	}
	return text, true
}

// binary returns node as a binary operation with operator op.
func binary(node ast.Node, op string) (*ast.BinaryOp, bool) {
	b, ok := node.(*ast.BinaryOp)
	if !ok || b.Operator != op {
		return nil, false
	}
	return b, true
}

// numberLiteral reports whether node is the plain number literal want.
func numberLiteral(node ast.Node, want int64) bool {
	n, ok := node.(*ast.NumberLiteral)
	if !ok {
		return false
	}
	v, err := parseDecimal(n.Value)
	return err == nil && v.IsInteger() && v.IntPart() == want
}
