// Package document provides document structure and parsing for CalcMark.
package document

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/CalcMark/go-calcmark/v2/spec/ast"
	"github.com/CalcMark/go-calcmark/v2/spec/parser"
	"github.com/CalcMark/go-calcmark/v2/spec/types"
)

// ParsedGlobals contains parsed global variable values ready for injection
// into the interpreter environment.
type ParsedGlobals struct {
	Values map[string]types.Type
}

// ParseGlobals parses the raw string values from frontmatter into typed CalcMark values.
// Only literal values are allowed (no expressions or calculations):
//   - Numbers: 42, 3.14, 1.5K, 25%
//   - Quantities: 10 meters, 5 kg, 100 MB
//   - Currencies: $100, 50 EUR
//   - Dates: Jan 15 2025, today
//   - Durations: 5 days, 2 weeks
//   - Booleans: true, false
//   - Rates: 100 MB/s, $50/hour
//
// Returns an error if any value cannot be parsed or is not a literal.
func ParseGlobals(rawGlobals map[string]string) (*ParsedGlobals, error) {
	result := &ParsedGlobals{
		Values: make(map[string]types.Type),
	}

	for name, exprStr := range rawGlobals {
		value, err := parseGlobalValue(name, exprStr)
		if err != nil {
			return nil, err
		}
		result.Values[name] = value
	}

	return result, nil
}

// ParseGlobalsOrdered parses globals in the specified key order.
// This ensures variables are processed in document order (frontmatter order).
func ParseGlobalsOrdered(rawGlobals map[string]string, keys []string) (*ParsedGlobals, error) {
	result := &ParsedGlobals{
		Values: make(map[string]types.Type),
	}

	for _, name := range keys {
		exprStr, ok := rawGlobals[name]
		if !ok {
			continue
		}
		value, err := parseGlobalValue(name, exprStr)
		if err != nil {
			return nil, err
		}
		result.Values[name] = value
	}

	return result, nil
}

// GlobalValueError says why one frontmatter global can't be read, in plain
// words with an example of what to type (go-calcmark#224 D5). Error()
// starts with the global's name; Reason() is the same text without it, for
// callers that already name the global (`@globals.start_date: ...`).
type GlobalValueError struct {
	Name   string
	reason string
}

func (e *GlobalValueError) Error() string  { return e.Name + ": " + e.reason }
func (e *GlobalValueError) Reason() string { return e.reason }

// globalValueExamples is shown when nothing more specific fits. Every
// example must read as a global (TestGlobalValueExamplesRead).
const globalValueExamples = "42, 8%, $1,200, 10 km, 3 weeks, Jan 3, 2027 or $50/hour"

// parseGlobalValue parses a single global variable value as a CalcMark literal.
func parseGlobalValue(name, exprStr string) (types.Type, error) {
	// Ensure expression ends with newline for parser
	input := exprStr
	if len(input) > 0 && input[len(input)-1] != '\n' {
		input = input + "\n"
	}

	nodes, err := parser.Parse(input)
	if err != nil || len(nodes) != 1 || !isLiteralNode(nodes[0]) {
		return nil, &GlobalValueError{Name: name, reason: unreadableGlobalReason(exprStr)}
	}

	// Evaluate the literal using the lightweight literal evaluator
	value, err := evalLiteral(nodes[0])
	if err != nil {
		return nil, &GlobalValueError{Name: name, reason: err.Error()}
	}

	return value, nil
}

var (
	// A value that mentions a month or weekday, an ordinal day, or a
	// numeric date shape is probably meant as a date.
	dateLike = regexp.MustCompile(`(?i)\b(jan|feb|mar|apr|may|jun|jul|aug|sep|sept|oct|nov|dec)[a-z]*\b|\b(mon|tue|wed|thu|fri|sat|sun)[a-z]*\b|\b\d{1,2}(st|nd|rd|th)\b|\b\d{1,4}[/.-]\d{1,2}[/.-]\d{1,4}\b`)
	// An operator between two operands reads as a calculation.
	calculationLike = regexp.MustCompile(`\S\s*[-+*/^×÷]\s*\S|[()=]`)
)

// unreadableGlobalReason says, in plain words, why a value isn't a single
// CalcMark value and what one looks like.
func unreadableGlobalReason(value string) string {
	v := strings.TrimSpace(value)
	switch {
	case v == "":
		return "type a value, like " + globalValueExamples + "."
	case dateLike.MatchString(v):
		return fmt.Sprintf("CalcMark can't read %q as a value. A date looks like Jan 3, 2027.", v)
	case calculationLike.MatchString(v):
		return fmt.Sprintf("%q is a calculation. Use a single value here, not a calculation, and do the math in the document.", v)
	default:
		return fmt.Sprintf("CalcMark can't read %q as a value. Values look like %s.", v, globalValueExamples)
	}
}

// isLiteralNode checks if an AST node is a literal value (not an expression).
func isLiteralNode(node ast.Node) bool {
	switch n := node.(type) {
	case *ast.NumberLiteral,
		*ast.QuantityLiteral,
		*ast.CurrencyLiteral,
		*ast.DateLiteral,
		*ast.RelativeDateLiteral,
		*ast.DurationLiteral,
		*ast.TimeLiteral,
		*ast.BooleanLiteral,
		*ast.RateLiteral:
		return true
	case *ast.Expression:
		// Unwrap Expression and check inner node
		return isLiteralNode(n.Expr)
	default:
		return false
	}
}
