package interpreter

import (
	"fmt"
	"math"
	"math/big"

	"github.com/shopspring/decimal"
)

// Limits on exponentiation. A few characters of source ("2 ^ 10000000") can
// otherwise ask for a number that fills memory.
const (
	// maxPowerExponent is the largest |exponent| the ^ operator accepts.
	maxPowerExponent = 1000

	// maxPowerDigits bounds a power's size: a result with more digits before
	// the decimal point is an error, and digits after it are rounded there.
	maxPowerDigits = 10_000

	// maxExponentPlaces is how many decimal places of an exponent count.
	maxExponentPlaces = 1000

	// realPowerDigits is the precision, in significant digits, of a
	// non-integer power too large for the decimal library's own method.
	realPowerDigits = 60

	// maxLibraryLnDigits and maxLibraryMagnitude bound the inputs given to
	// the decimal library's logarithm, whose cost grows with their cube.
	maxLibraryLnDigits  = 250
	maxLibraryMagnitude = 50

	// reciprocalPlaces is the decimal library's precision for a negative
	// exponent (decimal.PowPrecisionNegativeExponent).
	reciprocalPlaces = 16
)

// boundedExponent validates the right side of ^ and drops decimal places far
// beyond any effect on the result. O(digits of exp).
func boundedExponent(exp decimal.Decimal) (decimal.Decimal, error) {
	if magnitudeExceeds(exp, maxPowerExponent) {
		return decZero, fmt.Errorf("exponent %s exceeds maximum allowed magnitude (%d)", compactDecimal(exp), maxPowerExponent)
	}
	return limitPlaces(exp), nil
}

// boundedPow computes base^exp in bounded time and memory. It returns exactly
// what decimal.Pow does while that stays small. Past the limits it rounds
// digits after the decimal point, and fails when the digits before it number
// more than maxPowerDigits.
func boundedPow(base, exp decimal.Decimal) (decimal.Decimal, error) {
	exp = limitPlaces(exp)
	if base.IsZero() || exp.IsZero() {
		return base.Pow(exp), nil
	}

	resultLog := log10Abs(base) * float64(exp.Sign()) * math.Pow(10, log10Abs(exp))
	if resultLog >= maxPowerDigits {
		return decZero, fmt.Errorf("the result of this power is larger than %d digits", maxPowerDigits)
	}
	if resultLog < -maxPowerDigits-1 {
		return decZero, nil // smaller than the last decimal place kept
	}

	whole, frac := exp.Abs().QuoRem(decOne, 0)
	if !frac.IsZero() {
		base = writtenOut(base)
	}
	if exactPowIsSmall(base, whole) && (frac.IsZero() || libraryLnIsFast(base, exp)) {
		return base.Pow(exp), nil
	}

	var result decimal.Decimal
	switch {
	case frac.IsZero():
		result = powWhole(base, whole.BigInt(), maxPowerDigits)
	case base.IsNegative():
		return decZero, nil // no real result; decimal.Pow also gives zero
	default:
		result = powReal(base, whole, frac)
	}
	if exp.IsNegative() {
		return decOne.DivRound(result, reciprocalPlaces), nil
	}
	if -result.Exponent() > maxPowerDigits {
		result = result.Round(maxPowerDigits)
	}
	return result, nil
}

// writtenOut stores 1e6 as 1000000. They are equal, but decimal.Pow takes a
// positive stored exponent off the precision of its logarithm, which made
// 1e6 ^ 0.5 come out as 992.3. Larger numbers are left alone: powReal handles
// them however they are stored.
func writtenOut(d decimal.Decimal) decimal.Decimal {
	if d.Exponent() <= 0 || log10Abs(d) > maxLibraryMagnitude {
		return d
	}
	scale := decimal.NewFromInt(10).Pow(decimal.NewFromInt32(d.Exponent()))
	return decimal.NewFromBigInt(d.Coefficient(), 0).Mul(scale)
}

// exactPowIsSmall reports whether base^whole can be held exactly.
func exactPowIsSmall(base, whole decimal.Decimal) bool {
	n := math.Pow(10, log10Abs(whole))
	places := math.Abs(float64(base.Exponent())) * n
	digits := float64(base.NumDigits()) * n
	return places <= maxPowerDigits && digits <= 2*maxPowerDigits
}

// libraryLnIsFast reports whether decimal.Pow takes base^exp, for a
// non-integer exp, in well under a second.
func libraryLnIsFast(base, exp decimal.Decimal) bool {
	precision := base.NumDigits() + exp.NumDigits() - int(base.Exponent())
	return precision <= maxLibraryLnDigits && math.Abs(log10Abs(base)) <= maxLibraryMagnitude
}

// powWhole computes base^n by squaring, keeping digits significant digits at
// each step. O(log n) multiplications of at most that size.
func powWhole(base decimal.Decimal, n *big.Int, digits int) decimal.Decimal {
	square, result := roundSignificant(base, digits), decOne
	for i := range n.BitLen() {
		if i > 0 {
			square = roundSignificant(square.Mul(square), digits)
		}
		if n.Bit(i) == 1 {
			result = roundSignificant(result.Mul(square), digits)
		}
	}
	return result
}

// powReal computes base^(whole+frac) for a positive base. The base is split
// into m × 10^k with 1 <= m < 10, so logarithms are only taken of small
// numbers: base^y = m^whole × m^frac × 10^(k×y).
func powReal(base, whole, frac decimal.Decimal) decimal.Decimal {
	const guard = 20
	base = roundSignificant(base, realPowerDigits)
	k := int32(base.NumDigits()) - 1 + base.Exponent()
	m := base.Shift(-k)
	frac = frac.Round(realPowerDigits)

	tens := whole.Add(frac).Mul(decimal.NewFromInt32(k))
	wholeTens := tens.Floor()

	result := powWhole(m, whole.BigInt(), realPowerDigits+guard).
		Mul(powFraction(m, frac)).
		Mul(powFraction(decimal.NewFromInt(10), tens.Sub(wholeTens)))
	return roundSignificant(result, realPowerDigits).Shift(int32(wholeTens.IntPart()))
}

// powFraction computes m^frac to realPowerDigits places, for 1 <= m <= 10 and
// 0 <= frac < 1.
func powFraction(m, frac decimal.Decimal) decimal.Decimal {
	if frac.IsZero() || m.Equal(decOne) {
		return decOne
	}
	const precision = realPowerDigits + 10
	ln, err := m.Ln(precision)
	if err != nil { // only for m <= 0
		return decZero
	}
	pow, err := ln.Mul(frac).ExpTaylor(precision)
	if err != nil {
		return decZero
	}
	return pow
}

// limitPlaces rounds d to maxExponentPlaces decimal places. A value too small
// to show there becomes zero without being expanded.
func limitPlaces(d decimal.Decimal) decimal.Decimal {
	if -d.Exponent() <= maxExponentPlaces {
		return d
	}
	if log10Abs(d) < -maxExponentPlaces-1 {
		return decZero
	}
	return d.Round(maxExponentPlaces)
}

// roundSignificant keeps the leading digits digits of d.
func roundSignificant(d decimal.Decimal, digits int) decimal.Decimal {
	drop := d.NumDigits() - digits
	if drop <= 0 {
		return d
	}
	return d.Round(-d.Exponent() - int32(drop))
}

// magnitudeExceeds reports whether |d| > limit. Unlike decimal.Cmp it never
// expands a huge power of ten such as 1e99999999.
func magnitudeExceeds(d decimal.Decimal, limit int64) bool {
	size := log10Abs(d)
	if size < 0 {
		return false
	}
	if size > math.Log10(float64(limit))+1 {
		return true
	}
	return d.Abs().GreaterThan(decimal.NewFromInt(limit))
}

// log10Abs is log10(|d|) to float64 precision, and -Inf for zero.
// O(digits of d), whatever its exponent.
func log10Abs(d decimal.Decimal) float64 {
	if d.IsZero() {
		return math.Inf(-1)
	}
	mantissa := new(big.Float)
	exp2 := new(big.Float).SetInt(d.Coefficient()).MantExp(mantissa)
	m, _ := mantissa.Abs(mantissa).Float64()
	return math.Log10(m) + float64(exp2)*math.Log10(2) + float64(d.Exponent())
}

// compactDecimal prints d for an error message, in scientific notation when
// its trailing zeros would make it unreadably long.
func compactDecimal(d decimal.Decimal) string {
	const maxZeros = 20
	if d.Exponent() > maxZeros {
		return fmt.Sprintf("%se%d", d.Coefficient(), d.Exponent())
	}
	return d.String()
}
