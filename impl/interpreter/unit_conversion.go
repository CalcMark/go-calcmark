package interpreter

import (
	"fmt"

	"github.com/CalcMark/go-calcmark/v2/spec/types"
	"github.com/CalcMark/go-calcmark/v2/spec/units"
	"github.com/shopspring/decimal"
)

// evalQuantityOperation handles quantity + quantity with unit conversion
// USER REQUIREMENT: First-unit-wins rule
func evalQuantityOperation(left, right *types.Quantity, operator string) (types.Type, error) {
	if operator != "+" && operator != "-" {
		switch operator {
		case "*":
			return nil, fmt.Errorf("cannot multiply quantity by quantity — the result would be \"square %s\" which isn't a real unit. Use number() to get the raw values: number(%s) * number(%s)",
				left.Unit, left.String(), right.String())
		case "/":
			// Same-kind amounts divide to a plain ratio: 1 km / 250 m = 4.
			converted, err := convertQuantity(right, left.Unit)
			if err == nil {
				return evalNumberOperation(&types.Number{Value: left.Value}, &types.Number{Value: converted.Value}, "/")
			}
			// Different kinds divide to an amount per unit when the
			// divisor is a standard unit: 0.5 mol / 0.25 L = 2 mol/L.
			if isStandardUnit(right.Unit) {
				return quantityPerQuantity(left, right)
			}
			return nil, fmt.Errorf("can't divide %s by %s: they measure different things, so there is no ratio",
				left.String(), right.String())
		default:
			return nil, fmt.Errorf("unsupported quantity operation: %s", operator)
		}
	}

	// First-unit-wins: convert right to left's unit
	rightConverted, err := convertQuantity(right, left.Unit)
	if err != nil {
		return nil, fmt.Errorf("cannot %s incompatible units %s and %s: %w",
			operator, left.Unit, right.Unit, err)
	}

	var result decimal.Decimal
	switch operator {
	case "+":
		result = left.Value.Add(rightConverted.Value)
	case "-":
		result = left.Value.Sub(rightConverted.Value)
	}

	// Result is in left's unit (first-unit-wins)
	return &types.Quantity{Value: result, Unit: left.Unit}, nil
}

// isStandardUnit reports whether unit is one CalcMark knows how to convert
// (mol, L, kg), as opposed to a custom word (apples) or no unit at all.
func isStandardUnit(unit string) bool {
	category := categoryOf(unit)
	return category != "" && category != "time" && category != units.CategoryCustom
}

// quantityPerQuantity divides two amounts of different kinds into an amount
// per unit of the divisor: 10 g / 2 mL = 5 g/mL.
func quantityPerQuantity(left, right *types.Quantity) (types.Type, error) {
	ratio, err := evalNumberOperation(&types.Number{Value: left.Value}, &types.Number{Value: right.Value}, "/")
	if err != nil {
		return nil, err
	}
	value := ratio.(*types.Number).Value
	return types.NewRate(&types.Quantity{Value: value, Unit: left.Unit}, right.Unit), nil
}

// convertQuantity converts a quantity to the target unit.
// Delegates to the spec/units conversion registry.
func convertQuantity(qty *types.Quantity, targetUnit string) (*types.Quantity, error) {
	if qty.Unit == targetUnit {
		return qty, nil // No conversion needed
	}

	converted, err := units.Convert(qty.Value, qty.Unit, targetUnit)
	if err != nil {
		return nil, fmt.Errorf("cannot convert %s to %s (incompatible units)", qty.Unit, targetUnit)
	}

	return &types.Quantity{
		Value: converted,
		Unit:  targetUnit,
	}, nil
}
