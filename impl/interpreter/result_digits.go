package interpreter

import (
	"errors"
	"math"
	"slices"

	"github.com/CalcMark/go-calcmark/v2/spec/types"
	"github.com/shopspring/decimal"
)

// maxResultDigits bounds every calculated value the way maxPowerDigits bounds
// a power: more digits before the decimal point is an error, and digits after
// it are rounded there. Without it, a few lines that each multiply the last
// result by itself give numbers too long to calculate or print.
const maxResultDigits = maxPowerDigits

// ErrTooManyDigits reports a value past maxResultDigits.
var ErrTooManyDigits = errors.New("the result has more than 10000 digits")

// errTooLargeForFloat reports a number past float64's range, about 1.8e308,
// in a calculation done in float64.
var errTooLargeForFloat = errors.New("the number is too large for this calculation")

// fromFloat is decimal.NewFromFloat, which panics on infinity and NaN, with an
// error instead.
func fromFloat(f float64) (decimal.Decimal, error) {
	if math.IsInf(f, 0) || math.IsNaN(f) {
		return decZero, errTooLargeForFloat
	}
	return decimal.NewFromFloat(f), nil
}

// LimitDigits returns v with its digits after the decimal point rounded at the
// limit, or ErrTooManyDigits when it has too many before the point. v itself
// never changes. Fractions keep a tighter limit of their own. O(digits of v),
// and O(1) for a number of ordinary size.
func LimitDigits(v types.Type) (types.Type, error) {
	switch v := v.(type) {
	case *types.Number:
		return limitField(v, func(c *types.Number) *decimal.Decimal { return &c.Value })
	case *types.Currency:
		return limitField(v, func(c *types.Currency) *decimal.Decimal { return &c.Value })
	case *types.Percentage:
		return limitField(v, func(c *types.Percentage) *decimal.Decimal { return &c.Value })
	case *types.Duration:
		return limitField(v, func(c *types.Duration) *decimal.Decimal { return &c.Value })
	case *types.Quantity:
		return limitField(v, func(c *types.Quantity) *decimal.Decimal { return &c.Value })
	case *types.Rate:
		if v == nil || v.Amount == nil {
			return v, nil
		}
		amount, err := LimitDigits(v.Amount)
		if err != nil || amount == types.Type(v.Amount) {
			return v, err
		}
		limited := *v
		limited.Amount = amount.(*types.Quantity)
		return &limited, nil
	case *types.Array:
		return limitArray(v)
	}
	return v, nil
}

// limitField limits the number that field finds in v, copying v to change it.
func limitField[T any, P interface {
	*T
	types.Type
}](v P, field func(P) *decimal.Decimal) (types.Type, error) {
	if v == nil || withinDigits(*field(v)) {
		return v, nil
	}
	limited, err := limitDecimal(*field(v))
	if err != nil {
		return nil, err
	}
	c := *v
	*field(&c) = limited
	return P(&c), nil
}

func limitArray(v *types.Array) (types.Type, error) {
	if v == nil {
		return v, nil
	}
	var elements []types.Type // a copy, once an element changes
	for i, el := range v.Elements {
		limited, err := LimitDigits(el)
		if err != nil {
			return nil, err
		}
		if limited == el {
			continue
		}
		if elements == nil {
			elements = slices.Clone(v.Elements)
		}
		elements[i] = limited
	}
	if elements == nil {
		return v, nil
	}
	c := *v
	c.Elements = elements
	return &c, nil
}

// withinDigits reports whether d needs no limiting.
func withinDigits(d decimal.Decimal) bool {
	return d.Exponent() >= -maxResultDigits && digitsBeforePoint(d) <= maxResultDigits
}

// digitsBeforePoint is d's count of digits before the decimal point, and zero
// or less when it has none. It never writes out an exponent.
func digitsBeforePoint(d decimal.Decimal) int64 {
	return int64(d.NumDigits()) + int64(d.Exponent())
}

func limitDecimal(d decimal.Decimal) (decimal.Decimal, error) {
	switch digits := digitsBeforePoint(d); {
	case d.IsZero(), digits < -maxResultDigits:
		return decZero, nil // rounding would write out every zero first
	case digits > maxResultDigits:
		return decZero, ErrTooManyDigits
	}
	return d.Round(maxResultDigits), nil
}
