package interpreter

import (
	"fmt"

	"github.com/CalcMark/go-calcmark/v2/spec/ast"
	"github.com/CalcMark/go-calcmark/v2/spec/types"
	"github.com/shopspring/decimal"
)

// roundingMode turns a value and a count of decimal places into the
// rounded value. Places may be negative: round(1234, -2) = 1200.
type roundingMode func(v decimal.Decimal, places int32) decimal.Decimal

var roundingModes = map[string]roundingMode{
	// Round half away from zero, as people and spreadsheets do: 2.5 → 3.
	"round": func(v decimal.Decimal, places int32) decimal.Decimal { return v.Round(places) },
	"ceil":  func(v decimal.Decimal, places int32) decimal.Decimal { return v.RoundCeil(places) },
	"floor": func(v decimal.Decimal, places int32) decimal.Decimal { return v.RoundFloor(places) },
}

func evalRoundFunc(interp *Interpreter, f *ast.FunctionCall) (types.Type, error) {
	return evalRoundingFunc(interp, f, "round")
}

func evalCeilFunc(interp *Interpreter, f *ast.FunctionCall) (types.Type, error) {
	return evalRoundingFunc(interp, f, "ceil")
}

func evalFloorFunc(interp *Interpreter, f *ast.FunctionCall) (types.Type, error) {
	return evalRoundingFunc(interp, f, "floor")
}

func evalRoundingFunc(interp *Interpreter, f *ast.FunctionCall, name string) (types.Type, error) {
	args, err := interp.evalAllArgs(f)
	if err != nil {
		return nil, err
	}
	return applyRounding(name, args)
}

// applyRounding rounds the first argument to the places given by the
// optional second (default 0), keeping its unit or currency.
func applyRounding(name string, args []types.Type) (types.Type, error) {
	if len(args) < 1 || len(args) > 2 {
		return nil, fmt.Errorf("%s() takes a value and optionally a number of decimal places, like %s(2.75) or %s(2.75, 1)", name, name, name)
	}
	places := int32(0)
	if len(args) == 2 {
		p, err := wholePlaces(name, args[1])
		if err != nil {
			return nil, err
		}
		places = p
	}
	mode := roundingModes[name]
	return mapAmount(name, args[0], func(v decimal.Decimal) decimal.Decimal { return mode(v, places) })
}

// wholePlaces reads the decimal-places argument, which must be a whole
// plain number.
func wholePlaces(name string, arg types.Type) (int32, error) {
	n, ok := arg.(*types.Number)
	if !ok || !n.Value.IsInteger() {
		return 0, fmt.Errorf("%s(): the number of decimal places must be a whole number, like 2", name)
	}
	return int32(n.Value.IntPart()), nil
}

func evalAbsFunc(interp *Interpreter, f *ast.FunctionCall) (types.Type, error) {
	args, err := interp.evalAllArgs(f)
	if err != nil {
		return nil, err
	}
	if len(args) != 1 {
		return nil, fmt.Errorf("abs() takes one value, like abs(-5)")
	}
	return mapAmount("abs", args[0], decimal.Decimal.Abs)
}

// mapAmount applies fn to the amount inside a value and returns a value of
// the same kind: 3.456 kg stays in kg, $12.345 stays in dollars. A
// percentage is rounded as shown (12.345% → 12%), not as its fraction.
func mapAmount(name string, v types.Type, fn func(decimal.Decimal) decimal.Decimal) (types.Type, error) {
	hundred := decimal.NewFromInt(100)
	switch x := v.(type) {
	case *types.Number:
		return types.NewNumber(fn(x.Value)), nil
	case *types.Quantity:
		return &types.Quantity{Value: fn(x.Value), Unit: x.Unit, IsExplicit: x.IsExplicit}, nil
	case *types.Currency:
		return &types.Currency{Value: fn(x.Value), Symbol: x.Symbol, Code: x.Code}, nil
	case *types.Duration:
		return &types.Duration{Value: fn(x.Value), Unit: x.Unit}, nil
	case *types.Percentage:
		return types.NewPercentage(fn(x.Value.Mul(hundred)).Div(hundred)), nil
	case *types.Fraction:
		return mapAmount(name, fractionToQuantityOrNumber(x), fn)
	case *types.Rate:
		amount := &types.Quantity{Value: fn(x.Amount.Value), Unit: x.Amount.Unit}
		return &types.Rate{Amount: amount, PerUnit: x.PerUnit}, nil
	}
	return nil, fmt.Errorf("%s() needs a number, amount, money, duration or percentage, got %s", name, describeValue(v))
}

// fractionToQuantityOrNumber turns 3/2 cup into 1.5 cup and 3/2 into 1.5.
func fractionToQuantityOrNumber(f *types.Fraction) types.Type {
	n := fractionToNumber(f)
	if f.Unit == "" {
		return n
	}
	return &types.Quantity{Value: n.Value, Unit: f.Unit}
}
