package display

import (
	"strconv"
	"strings"

	"github.com/shopspring/decimal"
)

// Readable number display.
//
// A result must not hide the digits a reader typed or cares about
// (usability study 2026-12-12: "16.47" shown as "16.5", "5,024.97" shown as
// "5.03K", "1.6e-19" shown as "0"). The rules:
//
//   - Below a million, numbers are shown in full with group separators,
//     rounded to at least readableMinDecimals places and at least
//     readableSigFigs significant figures, then trailing zeros trimmed.
//   - From a million up to a quadrillion, the compact K/M/B/T form is kept
//     with up to three decimals ("1.235M", "23.3T"), unless the caller asks
//     for the full form.
//   - Below sciBelow and from sciFrom up, e-notation that can be typed back
//     in ("6.022e23", "1.6e-19") so a tiny value never collapses to 0.
const (
	readableSigFigs     = 4
	readableMinDecimals = 2
	compactDecimals     = 3
)

var (
	compactFrom = decimal.NewFromInt(1_000_000)
	sciFrom     = decimal.New(1, 15)
	sciBelow    = decimal.New(1, -3)
	// Explicit conversions ("x in hours") keep plain digits a little lower.
	sciBelowExplicit = decimal.New(1, -4)
	thousand         = decimal.NewFromInt(1000)
)

type compactStep struct {
	suffix  string
	divisor decimal.Decimal
}

var compactSteps = []compactStep{
	{"T", decimal.New(1, 12)},
	{"B", decimal.New(1, 9)},
	{"M", decimal.New(1, 6)},
}

// formatReadable formats a plain value per the rules above. full=true
// disables the compact K/M/B/T form (used for explicit conversions, where
// the reader asked for a specific unit and wants the actual number).
func (f Formatter) formatReadable(value decimal.Decimal, full bool) string {
	if value.IsZero() {
		return "0"
	}
	sign := ""
	if value.IsNegative() {
		sign = "-"
	}
	abs := value.Abs()
	tiny := sciBelow
	if full {
		tiny = sciBelowExplicit
	}

	switch {
	case abs.GreaterThanOrEqual(sciFrom) || abs.LessThan(tiny):
		return sign + f.formatENotation(abs)
	case !full && abs.GreaterThanOrEqual(compactFrom):
		return sign + f.formatCompact(abs)
	default:
		return sign + f.formatFull(abs, readableDecimals(abs))
	}
}

// readableDecimals returns how many decimal places show at least
// readableSigFigs significant figures and at least readableMinDecimals
// places, for a positive value below the e-notation threshold.
func readableDecimals(abs decimal.Decimal) int {
	intDigits := len(abs.Truncate(0).String())
	if abs.LessThan(decimal.NewFromInt(1)) {
		// Count leading zeros after the decimal point: 0.001234 → 2.
		intDigits = 0
		for x := abs; x.LessThan(decimal.New(1, -1)); x = x.Shift(1) {
			intDigits--
		}
	}
	return max(readableMinDecimals, readableSigFigs-intDigits)
}

// formatFull rounds a positive value to the given decimals, trims trailing
// zeros and applies the locale's group and decimal separators.
func (f Formatter) formatFull(abs decimal.Decimal, decimals int) string {
	s := abs.StringFixed(int32(decimals))
	intPart, fracPart, _ := strings.Cut(s, ".")
	fracPart = strings.TrimRight(fracPart, "0")
	out := f.insertGroupSeparators(intPart)
	if fracPart != "" {
		out += f.cfg.DecimalSep + fracPart
	}
	return out
}

// formatCompact formats a positive value of at least a million with a
// K/M/B/T suffix and up to compactDecimals decimals.
func (f Formatter) formatCompact(abs decimal.Decimal) string {
	for i, step := range compactSteps {
		if abs.LessThan(step.divisor) {
			continue
		}
		scaled := abs.Div(step.divisor).Round(compactDecimals)
		// Rounding can carry into the next step (999.9996M → 1000M → 1B).
		if scaled.GreaterThanOrEqual(thousand) && i > 0 {
			step = compactSteps[i-1]
			scaled = abs.Div(step.divisor).Round(compactDecimals)
		}
		return f.formatFull(scaled, compactDecimals) + step.suffix
	}
	return f.formatFull(abs, readableDecimals(abs))
}

// formatENotation formats a positive value as mantissa e exponent with up
// to readableSigFigs significant figures: 6.022e23, 1.6e-19, 2e-5.
func (f Formatter) formatENotation(abs decimal.Decimal) string {
	exp := int(abs.NumDigits()) - 1 + int(abs.Exponent())
	mantissa := abs.Shift(int32(-exp)).Round(readableSigFigs - 1)
	if mantissa.GreaterThanOrEqual(decimal.NewFromInt(10)) {
		exp++
		mantissa = abs.Shift(int32(-exp)).Round(readableSigFigs - 1)
	}
	m := mantissa.String()
	if strings.Contains(m, ".") {
		m = strings.TrimRight(strings.TrimRight(m, "0"), ".")
	}
	return f.localizeDecimal(m) + "e" + strconv.Itoa(exp)
}

// percentDecimals returns the decimal places for a percentage: two, or
// enough for three significant figures when it is below 1%.
func percentDecimals(abs decimal.Decimal) int {
	const percentSigFigs = 3
	if abs.GreaterThanOrEqual(decimal.NewFromInt(1)) {
		return readableMinDecimals
	}
	return max(readableMinDecimals, readableDecimals(abs)-(readableSigFigs-percentSigFigs))
}
