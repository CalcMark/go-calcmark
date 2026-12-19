package interpreter

import (
	"fmt"

	"github.com/CalcMark/go-calcmark/v2/format/display"
	"github.com/CalcMark/go-calcmark/v2/spec/ast"
	"github.com/CalcMark/go-calcmark/v2/spec/types"
)

// plainNumberConversionError explains why a plain number can't be
// converted ("n in days") and how to give it a unit first. expr is the
// node the user wrote on the left of "in"/"as"; unit is the target as
// typed.
func plainNumberConversionError(expr ast.Node, n *types.Number, unit string) error {
	value := display.Format(n)
	switch e := expr.(type) {
	case *ast.Identifier:
		return fmt.Errorf("%s is a plain number (%s), so it has no unit to convert; to make it %s, write %s * 1 %s", e.Name, value, unit, e.Name, unit)
	case *ast.NumberLiteral:
		return fmt.Errorf("%s has no unit to convert; to make it %s, write %s %s", value, unit, e.SourceText, unit)
	default:
		return fmt.Errorf("this is a plain number (%s), so it has no unit to convert; to make it %s, multiply it by 1 %s", value, unit, unit)
	}
}

// plainNumberRateError explains why "n per day" fails when n is a plain
// number, and how to make it a rate. period is the node after "per".
func plainNumberRateError(expr, period ast.Node, n *types.Number) error {
	value := display.Format(n)
	ident, isName := expr.(*ast.Identifier)
	unit, isUnit := period.(*ast.Identifier)
	if isName && isUnit {
		return fmt.Errorf("%s is a plain number (%s), not a rate; to make it %s per %s, write %s * 1 per %s", ident.Name, value, value, unit.Name, ident.Name, unit.Name)
	}
	return fmt.Errorf("a rate needs an amount with \"per\", got a plain number (%s); multiply it by 1 per <unit>, as in 15 * 1 per day", value)
}
