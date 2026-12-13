package interpreter

import (
	"fmt"

	"github.com/CalcMark/go-calcmark/v2/format/display"
	"github.com/CalcMark/go-calcmark/v2/spec/types"
	"github.com/shopspring/decimal"
)

// describeValue names a value for an error message in plain words, with
// the value as the reader sees it in results: "money ($4,680.00)".
// Error text must never show Go type names.
func describeValue(t types.Type) string {
	if t == nil {
		return "nothing"
	}
	return fmt.Sprintf("%s (%s)", valueKind(t), display.Format(t))
}

// valueKind is the plain-word name of a value's kind.
func valueKind(t types.Type) string {
	switch t.(type) {
	case *types.Number:
		return "number"
	case *types.Currency:
		return "money"
	case *types.Quantity:
		return "quantity"
	case *types.Duration:
		return "duration"
	case *types.Rate:
		return "rate"
	case *types.Date:
		return "date"
	case *types.Period:
		return "period"
	case *types.Percentage:
		return "percentage"
	case *types.Fraction:
		return "fraction"
	case *types.Boolean:
		return "true/false value"
	case *types.Array:
		return "list"
	case *types.Table:
		return "table"
	case *types.Text:
		return "text"
	default:
		return "value"
	}
}

// comparisonError explains why two values cannot be compared and, when
// there is an obvious fix, how to write it.
func comparisonError(left, right types.Type, operator string) error {
	msg := fmt.Sprintf("can't compare %s with %s", describeValue(left), describeValue(right))
	if hint := comparisonHint(left, right); hint != "" {
		msg += ": " + hint
	}
	return fmt.Errorf("%s", msg)
}

// comparisonHint suggests how to make two values comparable, or "".
func comparisonHint(left, right types.Type) string {
	if c, n, ok := currencyAndNumber(left, right); ok {
		return fmt.Sprintf("write %s%s so both sides are money", c.Symbol, shortNumber(n.Value))
	}
	_, lRate := left.(*types.Rate)
	_, rRate := right.(*types.Rate)
	if lRate != rRate {
		return "a rate is an amount per period; multiply it by a duration (rate * 12 months) or compare it with another rate"
	}
	return "both sides need the same kind of value"
}

// currencyAndNumber returns the money and plain-number operands when one
// side is each.
func currencyAndNumber(a, b types.Type) (*types.Currency, *types.Number, bool) {
	if c, ok := a.(*types.Currency); ok {
		if n, ok := b.(*types.Number); ok {
			return c, n, true
		}
	}
	if c, ok := b.(*types.Currency); ok {
		if n, ok := a.(*types.Number); ok {
			return c, n, true
		}
	}
	return nil, nil, false
}

// shortNumber writes a number the way people type it in notes: exact
// thousands and millions get k and M ("5k"), anything else stays as is.
func shortNumber(v decimal.Decimal) string {
	million := decimal.NewFromInt(1_000_000)
	thousand := decimal.NewFromInt(1_000)
	switch {
	case !v.IsZero() && v.Mod(million).IsZero():
		return v.Div(million).String() + "M"
	case !v.IsZero() && v.Mod(thousand).IsZero():
		return v.Div(thousand).String() + "k"
	default:
		return v.String()
	}
}
