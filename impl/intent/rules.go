package intent

import (
	"strings"

	"github.com/CalcMark/go-calcmark/v2/spec/ast"
	"github.com/CalcMark/go-calcmark/v2/spec/types"
	"github.com/shopspring/decimal"
)

func parseDecimal(s string) (decimal.Decimal, error) {
	return decimal.NewFromString(strings.ReplaceAll(s, ",", ""))
}

// shareAsPercent: "X / Y" whose result is a plain number strictly
// between -1 and 1 (not 0) reads as a share: "X as % of Y".
func shareAsPercent(expr ast.Node, src string, _ EvalFunc) (string, func(orig, rewrite types.Type) bool, bool) {
	div, ok := binary(expr, "/")
	if !ok {
		return "", nil, false
	}
	text, ok := asPercentOf(div, src)
	if !ok {
		return "", nil, false
	}
	agrees := func(orig, rewrite types.Type) bool {
		n, ok := orig.(*types.Number)
		if !ok || n.Value.IsZero() || n.Value.Abs().GreaterThanOrEqual(decimal.NewFromInt(1)) {
			return false
		}
		p, ok := rewrite.(*types.Percentage)
		return ok && p.Value.Equal(n.Value)
	}
	return text, agrees, true
}

// shareTimes100: "X / Y * 100" or "(X / Y) * 100" is a share written
// as a percentage number: "X as % of Y".
func shareTimes100(expr ast.Node, src string, _ EvalFunc) (string, func(orig, rewrite types.Type) bool, bool) {
	mul, ok := binary(expr, "*")
	if !ok || !numberLiteral(mul.Right, 100) {
		return "", nil, false
	}
	div, ok := binary(mul.Left, "/")
	if !ok {
		return "", nil, false
	}
	text, ok := asPercentOf(div, src)
	if !ok {
		return "", nil, false
	}
	agrees := func(orig, rewrite types.Type) bool {
		n, ok := orig.(*types.Number)
		if !ok || n.Value.IsZero() {
			return false
		}
		p, ok := rewrite.(*types.Percentage)
		return ok && p.Value.Mul(decimal.NewFromInt(100)).Equal(n.Value)
	}
	return text, agrees, true
}

// asPercentOf writes div's operands as "X as % of Y".
func asPercentOf(div *ast.BinaryOp, src string) (string, bool) {
	x, ok := operand(div.Left, src)
	if !ok {
		return "", false
	}
	y, ok := operand(div.Right, src)
	if !ok {
		return "", false
	}
	return x + " as % of " + y, true
}

// percentOfValue: "V * N / 100", "N * V / 100" and "V / 100 * N", with
// N a number literal, are "N% of V".
func percentOfValue(expr ast.Node, src string, _ EvalFunc) (string, func(orig, rewrite types.Type) bool, bool) {
	value, n, ok := partOfHundred(expr)
	if !ok {
		return "", nil, false
	}
	v, ok := operand(value, src)
	if !ok {
		return "", nil, false
	}
	return n.Value + "% of " + v, sameValue, true
}

// partOfHundred splits the three spellings of "N/100 of V" into V and N.
func partOfHundred(expr ast.Node) (ast.Node, *ast.NumberLiteral, bool) {
	// V * N / 100 or N * V / 100
	if div, ok := binary(expr, "/"); ok && numberLiteral(div.Right, 100) {
		if mul, ok := binary(div.Left, "*"); ok {
			if n, ok := mul.Right.(*ast.NumberLiteral); ok {
				return mul.Left, n, true
			}
			if n, ok := mul.Left.(*ast.NumberLiteral); ok {
				return mul.Right, n, true
			}
		}
	}
	// V / 100 * N
	if mul, ok := binary(expr, "*"); ok {
		if div, ok := binary(mul.Left, "/"); ok && numberLiteral(div.Right, 100) {
			if n, ok := mul.Right.(*ast.NumberLiteral); ok {
				return div.Left, n, true
			}
		}
	}
	return nil, nil, false
}

// unitStep: a duration or byte amount divided by the factor between two
// units ("m / 60" with m in minutes, "s / 1024 / 1024" with s in bytes)
// is a unit change: "m in hours", "s in MiB".
func unitStep(expr ast.Node, src string, eval EvalFunc) (string, func(orig, rewrite types.Type) bool, bool) {
	base, divisors, ok := divisionChain(expr)
	if !ok {
		return "", nil, false
	}
	factor := decimal.NewFromInt(1)
	for _, d := range divisors {
		v, err := eval(sourceOf(d, src))
		if err != nil {
			return "", nil, false
		}
		n, ok := v.(*types.Number)
		if !ok {
			return "", nil, false
		}
		factor = factor.Mul(n.Value)
	}
	baseText, ok := operand(base, src)
	if !ok {
		return "", nil, false
	}
	baseValue, err := eval(baseText)
	if err != nil {
		return "", nil, false
	}
	target, ok := stepTarget(baseValue, factor)
	if !ok {
		return "", nil, false
	}
	return baseText + " in " + target, sameNumber, true
}

// divisionChain unwinds "B / d1 / d2 ..." into B and its divisors. Each
// divisor must be free of names, so only constant steps count.
func divisionChain(expr ast.Node) (ast.Node, []ast.Node, bool) {
	var divisors []ast.Node
	node := expr
	for {
		div, ok := binary(node, "/")
		if !ok {
			break
		}
		if !constant(div.Right) {
			return nil, nil, false
		}
		divisors = append(divisors, div.Right)
		node = div.Left
	}
	return node, divisors, len(divisors) > 0
}

// constant reports whether node is built only from number literals.
func constant(node ast.Node) bool {
	switch n := node.(type) {
	case *ast.NumberLiteral:
		return true
	case *ast.BinaryOp:
		return constant(n.Left) && constant(n.Right)
	}
	return false
}

// sourceOf returns node's source text within src.
func sourceOf(node ast.Node, src string) string {
	r := node.GetRange()
	return src[r.Start.Column-1 : r.End.Column-1]
}

// unitSteps maps a unit to the units reached by dividing by a factor.
// Keys are singular and lower case (see unitKey).
var unitSteps = map[string]map[int64]string{
	"minute": minuteSteps, "min": minuteSteps,
	"second": secondSteps, "sec": secondSteps,
	"byte": byteSteps, "b": byteSteps,
}

var (
	minuteSteps = map[int64]string{60: "hours"}
	secondSteps = map[int64]string{60: "minutes", 3600: "hours"}
	byteSteps   = map[int64]string{
		1024: "KiB", 1024 * 1024: "MiB", 1024 * 1024 * 1024: "GiB",
		1000: "KB", 1000 * 1000: "MB", 1000 * 1000 * 1000: "GB",
	}
)

// unitKey is unit in lower case without a plural "s" ("Minutes" →
// "minute"). Durations and quantities spell units either way.
func unitKey(unit string) string {
	u := strings.ToLower(unit)
	if len(u) > 1 {
		u = strings.TrimSuffix(u, "s")
	}
	return u
}

// stepTarget names the unit v reaches when divided by factor.
func stepTarget(v types.Type, factor decimal.Decimal) (string, bool) {
	if !factor.IsInteger() {
		return "", false
	}
	var unit string
	switch t := v.(type) {
	case *types.Duration:
		unit = t.Unit
	case *types.Quantity:
		unit = t.Unit
	default:
		return "", false
	}
	target, ok := unitSteps[unitKey(unit)][factor.IntPart()]
	return target, ok
}

// sameValue: the rewrite shows the same type and amount as the original.
func sameValue(orig, rewrite types.Type) bool {
	return orig.String() == rewrite.String()
}

// sameNumber: the rewrite shows the same number, in a different unit.
func sameNumber(orig, rewrite types.Type) bool {
	a, okA := amount(orig)
	b, okB := amount(rewrite)
	return okA && okB && a.Sub(b).Abs().LessThan(decimal.New(1, -9))
}

// amount is the number a duration or quantity shows.
func amount(v types.Type) (decimal.Decimal, bool) {
	switch t := v.(type) {
	case *types.Duration:
		return t.Value, true
	case *types.Quantity:
		return t.Value, true
	}
	return decimal.Decimal{}, false
}
