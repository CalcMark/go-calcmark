package interpreter

import (
	"fmt"

	"github.com/CalcMark/go-calcmark/v2/spec/ast"
	"github.com/CalcMark/go-calcmark/v2/spec/types"
)

// evalPercentOff evaluates "N% off X" as X - N%, the price after the
// discount. The trailing form with no base is only meaningful as the right
// operand of * or - (see evalTrailingPercentOff).
func (interp *Interpreter) evalPercentOff(n *ast.PercentOff) (types.Type, error) {
	pct, err := interp.evalOffPercentage(n.Percentage)
	if err != nil {
		return nil, err
	}
	if n.Base == nil {
		return nil, fmt.Errorf("%s off needs something to take it off: write %s off price, or price - %s", pct, pct, pct)
	}
	base, err := interp.evalNode(n.Base)
	if err != nil {
		return nil, err
	}
	return evalBinaryOperation(base, pct, "-")
}

// evalTrailingPercentOff evaluates "left * N% off" and "left - N% off" as
// left after the discount. Any other operator has no clear meaning.
func (interp *Interpreter) evalTrailingPercentOff(op string, left ast.Node, off *ast.PercentOff) (types.Type, error) {
	pct, err := interp.evalOffPercentage(off.Percentage)
	if err != nil {
		return nil, err
	}
	if op != "*" && op != "-" {
		return nil, fmt.Errorf("%q with %s off is unclear: for the price after the discount write price - %s, or %s off price", op, pct, pct, pct)
	}
	return interp.evalPercentOff(&ast.PercentOff{Percentage: off.Percentage, Base: left, Range: off.Range})
}

// evalOffPercentage evaluates the discount and requires a percentage, so
// "0.15 off" never silently subtracts 0.15.
func (interp *Interpreter) evalOffPercentage(node ast.Node) (*types.Percentage, error) {
	v, err := interp.evalNode(node)
	if err != nil {
		return nil, err
	}
	pct, ok := v.(*types.Percentage)
	if !ok {
		return nil, fmt.Errorf("\"off\" needs a percentage, like 15%% off price; got %s", v)
	}
	return pct, nil
}
