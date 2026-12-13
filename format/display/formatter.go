package display

import (
	"fmt"
	"math"
	"strings"

	"github.com/CalcMark/go-calcmark/v2/spec/types"
	"github.com/CalcMark/go-calcmark/v2/spec/units"
	"github.com/goodsign/monday"
	"github.com/shopspring/decimal"
)

// maxSeparatorInputLen is the maximum string length before separator insertion.
// Prevents pathological values from causing excessive allocations.
const maxSeparatorInputLen = 1000

// Formatter formats CalcMark types for human-readable display.
// It is a value type wrapping a DisplayConfig.
// Use NewFormatter to create one, or DefaultFormatter() for en-US defaults.
type Formatter struct {
	cfg         DisplayConfig
	measurement *units.MeasurementConfig // nil = no annotation
	strict      bool                     // annotate bare ambiguous units in output
}

// NewFormatter creates a Formatter from a DisplayConfig.
func NewFormatter(cfg DisplayConfig) Formatter {
	return Formatter{cfg: cfg}
}

// DefaultFormatter returns a Formatter with en-US defaults.
func DefaultFormatter() Formatter {
	return NewFormatter(DefaultConfig())
}

// SetMeasurement configures the formatter to annotate bare ambiguous units
// in output. When strict is true (the default), bare units like "oz" are
// displayed as "us oz" or "troy oz" depending on the active convention.
func (f *Formatter) SetMeasurement(mc *units.MeasurementConfig, strict bool) {
	f.measurement = mc
	f.strict = strict
}

// annotateUnit returns the display unit name. In strict mode, bare ambiguous
// units are prefixed with their convention (e.g., "oz" → "us oz").
// Already-qualified units pass through unchanged.
func (f Formatter) annotateUnit(unit string) string {
	if !f.strict || f.measurement == nil {
		return unit
	}
	prefix := units.ConventionPrefix(unit, f.measurement)
	if prefix == "" {
		return unit
	}
	return prefix + " " + unit
}

// Config returns the underlying DisplayConfig.
func (f Formatter) Config() DisplayConfig {
	return f.cfg
}

// Format returns a human-readable string representation of any CalcMark type.
func (f Formatter) Format(t types.Type) string {
	if t == nil {
		return ""
	}

	switch v := t.(type) {
	case *types.Number:
		if v.IsPrecise {
			return f.formatExplicitNumber(v.Value)
		}
		if v.IsNapkin {
			// A napkin estimate asks for a rough figure: keep the compact,
			// rounded form.
			return "~" + f.formatWithSuffix(roundForDisplay(v.Value), "")
		}
		return f.FormatNumber(v.Value)
	case *types.Quantity:
		return f.FormatQuantity(v)
	case *types.Rate:
		return f.FormatRate(v)
	case *types.Currency:
		return f.FormatCurrency(v)
	case *types.Duration:
		return f.FormatDuration(v)
	case *types.Date:
		return f.FormatDate(v)
	case *types.Boolean:
		return v.String()
	case *types.Fraction:
		// Fractions with units: use Unicode fraction if normalization won't change the unit
		// (e.g., "1/2 tomato" → "½ tomato"). For known physical units where normalization
		// selects a better display unit (e.g., 287/2 pint → ~18 gal), delegate to
		// FormatQuantity which handles auto-scaling.
		if v.Unit != "" {
			_, normUnit := NormalizeForDisplay(v.ToDecimal(), v.Unit)
			if f.cfg.UnicodeFractions && normUnit == v.Unit {
				return FormatFractionUnicode(v)
			}
			return f.FormatQuantity(&types.Quantity{Value: v.ToDecimal(), Unit: v.Unit})
		}
		if f.cfg.UnicodeFractions {
			return FormatFractionUnicode(v)
		}
		return v.String()
	case *types.Percentage:
		return f.FormatPercentage(v)
	case *types.Time:
		return v.String()
	case *types.Period:
		return f.FormatPeriod(v)
	case *types.Array:
		// `[a, b, c]` with every element formatted as it would be alone
		// (go-calcmark#118, R14).
		parts := make([]string, len(v.Elements))
		for i, el := range v.Elements {
			parts[i] = f.Format(el)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case *types.Text:
		return v.Value
	default:
		return fmt.Sprintf("%v", t)
	}
}

// FormatNumber formats a decimal number in human-readable form.
// Applies magnitude-based rounding to keep computed results readable
// (e.g., 113.097… → 113, 19.209… → 19.2).
func (f Formatter) FormatNumber(value decimal.Decimal) string {
	return f.formatReadable(value, false)
}

// FormatQuantity formats a quantity (value + unit) in human-readable form.
func (f Formatter) FormatQuantity(q *types.Quantity) string {
	if q == nil {
		return ""
	}

	// Explicit conversions (via `in`/`as`) skip auto-scaling to respect user intent.
	// Use scientific notation for extreme values to keep output readable.
	if q.IsExplicit {
		return f.formatExplicitQuantity(q)
	}

	// Annotate bare ambiguous units in strict mode (e.g., "oz" → "us oz").
	// This is a display-only concern — the underlying value is unchanged.
	displayUnit := f.annotateUnit(q.Unit)

	normValue, normUnit := NormalizeForDisplay(q.Value, q.Unit)

	var result string
	if normUnit != q.Unit {
		// Unit was normalized (auto-scaled). Annotate the normalized unit.
		result = f.formatNormalizedQuantity(normValue, f.annotateUnit(normUnit))
	} else {
		switch {
		case q.IsPrecise:
			result = f.formatWithSuffix(q.Value, displayUnit)
		case q.IsNapkin:
			result = f.formatWithSuffix(roundForDisplay(q.Value), displayUnit)
		default:
			result = f.formatReadable(q.Value, false) + " " + displayUnit
		}
	}

	if q.IsNapkin {
		return "~" + result
	}
	return result
}

// formatExplicitQuantity formats a quantity whose unit was explicitly chosen.
// Skips NormalizeForDisplay. Uses scientific notation for extreme values.
func (f Formatter) formatExplicitQuantity(q *types.Quantity) string {
	fv, _ := q.Value.Float64()

	// Guard against values beyond float64 range
	if math.IsInf(fv, 0) || math.IsNaN(fv) {
		s := q.Value.String()
		if q.Unit == "" {
			return s
		}
		return s + " " + q.Unit
	}

	absVal := math.Abs(fv)

	// Use scientific notation for extreme values (check original magnitude)
	if absVal != 0 && (absVal < 1e-4 || absVal >= 1e12) {
		s := f.localizeDecimal(fmt.Sprintf("%g", fv))
		if q.Unit == "" {
			return s
		}
		return s + " " + q.Unit
	}

	// Format without K/M/B/T suffixes — explicit conversions show the actual number
	var numStr string
	if q.IsPrecise {
		numStr = f.formatExplicitNumber(q.Value)
	} else {
		numStr = f.formatReadable(q.Value, true)
	}
	if q.Unit == "" {
		return numStr
	}
	return numStr + " " + q.Unit
}

// FormatRate formats a rate (quantity per time) in human-readable form.
// When the rate's amount unit is a currency symbol ($, €, £, ¥), the symbol
// is rendered as a prefix (e.g., "$363.46/day") matching FormatCurrency style.
func (f Formatter) FormatRate(r *types.Rate) string {
	if r == nil || r.Amount == nil {
		return "0/s"
	}

	timeAbbrev := abbreviateTimeUnit(r.PerUnit)

	// Currency-symbol rates: format like "$363.46/day" not "363.46 $/day"
	if _, isCurrencySymbol := types.SymbolToCode[r.Amount.Unit]; isCurrencySymbol {
		cur := types.NewCurrency(r.Amount.Value, r.Amount.Unit)
		return fmt.Sprintf("%s/%s", f.FormatCurrency(cur), timeAbbrev)
	}

	normValue, normUnit := NormalizeForDisplay(r.Amount.Value, r.Amount.Unit)

	if normUnit != r.Amount.Unit {
		numStr := f.formatNormalizedQuantity(normValue, normUnit)
		return fmt.Sprintf("%s/%s", numStr, timeAbbrev)
	}

	numStr := f.formatReadable(r.Amount.Value, false) + " " + r.Amount.Unit
	return fmt.Sprintf("%s/%s", numStr, timeAbbrev)
}

// FormatCurrency formats a currency value in human-readable form.
func (f Formatter) FormatCurrency(c *types.Currency) string {
	if c == nil {
		return ""
	}

	symbol := types.GetCurrencySymbol(c.Code)

	sep := ""
	if symbol == c.Code {
		sep = " "
	}

	absValue, _ := c.Value.Abs().Float64()
	isNegative := c.Value.IsNegative()

	decimals := getCurrencyDecimals(c.Code)

	// Money is shown in full with group separators ($25,028.57): a
	// compact $25.03K hides the very digits a budget is about. Only a
	// napkin estimate keeps the K/M/B suffix, since it is asking for a
	// rough figure.
	var numStr string
	switch {
	case c.IsNapkin && absValue >= 10000:
		numStr = f.formatNumberWithSuffix(c.Value.Abs())
	case absValue >= 1000:
		numStr = f.formatCurrencyWithSeparators(c.Value.Abs(), decimals)
	default:
		// Small values: use decimal.StringFixed() then replace decimal separator.
		// A sub-cent price keeps two significant figures ($0.008, not $0.01).
		numStr = f.localizeDecimal(formatMoneySmall(c.Value.Abs(), decimals))
	}

	var result string
	if isNegative {
		result = "-" + symbol + sep + numStr
	} else {
		result = symbol + sep + numStr
	}
	if c.IsNapkin {
		return "~" + result
	}
	return result
}

// formatMoneySmall formats a money amount below 1000 with the currency's
// usual decimal places. A non-zero amount below one cent (one minor unit)
// keeps two significant figures instead of rounding away: $0.008, $0.0085.
func formatMoneySmall(abs decimal.Decimal, currencyDecimals int) string {
	minorUnit := decimal.New(1, int32(-currencyDecimals))
	if abs.IsZero() || abs.GreaterThanOrEqual(minorUnit) {
		return abs.StringFixed(int32(currencyDecimals))
	}
	leadingZeros := 0
	for x := abs; x.LessThan(decimal.New(1, -1)); x = x.Shift(1) {
		leadingZeros++
	}
	s := abs.StringFixed(int32(leadingZeros + 2))
	intPart, frac, _ := strings.Cut(s, ".")
	frac = strings.TrimRight(frac, "0")
	for len(frac) < currencyDecimals {
		frac += "0"
	}
	return intPart + "." + frac
}

// FormatDuration formats a duration in human-readable form.
func (f Formatter) FormatDuration(d *types.Duration) string {
	if d == nil {
		return ""
	}
	number := f.formatReadable(d.Value, false)
	return fmt.Sprintf("%s %s", number, durationUnitFor(number, d.Unit))
}

// durationUnitFor names a duration unit in the singular when the shown
// number is one and in the plural otherwise: "1 hour", "2 hours",
// "0.5 days". Every duration unit forms its plural with a trailing "s".
// Units outside the duration table pass through unchanged.
func durationUnitFor(number, unit string) string {
	singular := strings.TrimSuffix(unit, "s")
	if !types.IsValidDurationUnit(singular) || !types.IsValidDurationUnit(singular+"s") {
		return unit
	}
	if number == "1" || number == "-1" {
		return singular
	}
	return singular + "s"
}

// FormatDate formats a date in locale-aware short form.
// Uses abbreviated day-of-week and month names with locale-specific ordering.
// Examples: "Wed, Jan 12, 2025" (en-US), "Mi., 12. Jan. 2025" (de-DE).
//
// When DisplayConfig.DateFormat is set, that DSL string overrides the
// locale default — see date_format_dsl.go for the supported tokens
// (MON dd, YYYY etc.). The locale still applies to month / weekday
// names within the custom layout.
//
// The machine-readable Date.String() ("Monday, January 2, 2006") is intentionally
// different — it is the model layer's precise representation. This method is the
// display layer's human-friendly form.
func (f Formatter) FormatDate(d *types.Date) string {
	if d == nil {
		return ""
	}
	if f.cfg.DateFormat != "" {
		df := getDateFormat(f.cfg.Tag)
		return formatDateWithDSL(d.Time, f.cfg.DateFormat, df.locale)
	}
	df := getDateFormat(f.cfg.Tag)
	return formatDate(d.Time, df)
}

// FormatPeriod renders a Period for human display as a compact
// start–end range using the dd-MON-YYYY layout:
//
//	Q1                       → "01-Jan-2026 – 31-Mar-2026"
//	this fiscal quarter      → "01-Apr-2026 – 30-Jun-2026"
//	April                    → "01-Apr-2026 – 30-Apr-2026"
//	between Apr 15 and Jul 4 → "15-Apr-2026 – 04-Jul-2026"
//
// Why no kind label: the source already names the period
// (`this fiscal quarter`, `Q1`, etc.). Echoing the label as part
// of the result is redundant — same reason `today` resolves to a
// formatted date without echoing "today". Period values surface
// the boundaries; the kind context lives in the source line.
//
// Why dd-MON-YYYY (not the regular FormatDate output): a Period
// renders TWO dates side-by-side, so each one needs to be compact.
// FormatDate's day-of-week prefix ("Wed, Apr 1, 2026") is great
// for a single Date but reads as noise when twinned. dd-MON-YYYY
// is unambiguous (no MM/DD vs DD/MM ambiguity) and locale-aware
// for the month abbreviation via the existing monday library.
//
// The kind label is still available via Period.String() for
// diagnostics / debug output / JSON `value` field, where the
// surrounding source isn't visible.
func (f Formatter) FormatPeriod(p *types.Period) string {
	if p == nil {
		return ""
	}
	if p.Start == nil || p.End == nil {
		// Defensive: every factory in spec/types/period.go populates
		// both. Fall back to the kind label if invariant breaks.
		return p.String()
	}
	df := getDateFormat(f.cfg.Tag)

	// Resolution order:
	//   1. PeriodDateFormat (period-specific override)
	//   2. DateFormat       (general date override)
	//   3. dd-MON-YYYY      (compact default tuned for twin display)
	dsl := f.cfg.PeriodDateFormat
	if dsl == "" {
		dsl = f.cfg.DateFormat
	}
	if dsl != "" {
		startStr := formatDateWithDSL(p.Start.Time, dsl, df.locale)
		endStr := formatDateWithDSL(p.End.Time, dsl, df.locale)
		return startStr + " – " + endStr
	}

	const layout = "02-Jan-2006"
	startStr := monday.Format(p.Start.Time, layout, df.locale)
	endStr := monday.Format(p.End.Time, layout, df.locale)
	return startStr + " – " + endStr
}

// FormatPercentage formats a percentage in human-readable form.
// Applies magnitude-based rounding to the display value (e.g., 62.166…% → 62.2%).
func (f Formatter) FormatPercentage(p *types.Percentage) string {
	hundred := decimal.NewFromInt(100)
	pct := p.Value.Mul(hundred)
	// Keep the precision a reader typed: up to two decimals, more only for
	// tiny percentages (8.25%, 33.33%, 7.35%, 0.0123%).
	sign := ""
	if pct.IsNegative() {
		sign = "-"
	}
	if pct.IsZero() {
		return "0%"
	}
	return sign + f.formatFull(pct.Abs(), percentDecimals(pct.Abs())) + "%"
}

// formatExplicitNumber formats a number with comma separators but without K/M/B/T suffixes.
// Used for explicit conversions where the user chose a specific unit.
func (f Formatter) formatExplicitNumber(value decimal.Decimal) string {
	fv, _ := value.Float64()

	if fv == math.Floor(fv) {
		// Integer: format with thousand separators
		intStr := fmt.Sprintf("%d", int64(fv))
		return f.insertGroupSeparators(intStr)
	}

	// Decimal: format with precision, trim trailing zeros, add group separators to integer part
	str := fmt.Sprintf("%.6f", fv)
	str = strings.TrimRight(strings.TrimRight(str, "0"), ".")

	parts := strings.Split(str, ".")
	intPart := f.insertGroupSeparators(parts[0])
	if len(parts) == 2 {
		return f.localizeDecimal(intPart + "." + parts[1])
	}
	return intPart
}

// formatWithSuffix formats a number with optional unit suffix using K/M/B/T.
func (f Formatter) formatWithSuffix(value decimal.Decimal, unit string) string {
	numStr := f.formatNumberWithSuffix(value)
	if unit == "" {
		return numStr
	}
	return fmt.Sprintf("%s %s", numStr, unit)
}

// formatNormalizedQuantity formats a value+unit that has already been normalized.
func (f Formatter) formatNormalizedQuantity(value decimal.Decimal, unit string) string {
	numStr := f.formatReadable(value, false)
	return fmt.Sprintf("%s %s", numStr, unit)
}

// formatNumberWithSuffix formats a number using K/M/B/T suffixes.
// K/M/B/T letters are always English; the decimal separator within suffix
// numbers localizes (e.g., "1,5M" in de-DE).
func (f Formatter) formatNumberWithSuffix(value decimal.Decimal) string {
	absValue, _ := value.Abs().Float64()
	isNegative := value.IsNegative()

	if absValue < 1000 {
		return f.formatSmallNumber(value)
	}

	var suffix string
	var divisor float64

	switch {
	case absValue >= 1e12:
		suffix = "T"
		divisor = 1e12
	case absValue >= 1e9:
		suffix = "B"
		divisor = 1e9
	case absValue >= 1e6:
		suffix = "M"
		divisor = 1e6
	default:
		suffix = "K"
		divisor = 1e3
	}

	scaled := absValue / divisor

	var result string
	if scaled == math.Floor(scaled) {
		result = fmt.Sprintf("%d%s", int(scaled), suffix)
	} else if scaled*10 == math.Floor(scaled*10) {
		// One decimal place — localize the decimal separator
		numPart := fmt.Sprintf("%.1f", scaled)
		numPart = f.localizeDecimal(numPart)
		result = numPart + suffix
	} else {
		// Two decimal places, trim trailing zeros — localize the decimal separator
		numPart := fmt.Sprintf("%.2f", scaled)
		numPart = strings.TrimRight(strings.TrimRight(numPart, "0"), ".")
		numPart = f.localizeDecimal(numPart)
		result = numPart + suffix
	}

	if isNegative {
		return "-" + result
	}
	return result
}

// formatSmallNumber formats numbers < 1000 with appropriate precision.
// Uses locale-aware decimal separator.
func (f Formatter) formatSmallNumber(value decimal.Decimal) string {
	fv, _ := value.Float64()

	if fv == math.Floor(fv) {
		return fmt.Sprintf("%d", int(fv))
	}

	// Format with up to 6 decimal places, trim trailing zeros
	str := fmt.Sprintf("%.6f", fv)
	str = strings.TrimRight(strings.TrimRight(str, "0"), ".")

	return f.localizeDecimal(str)
}

// formatCurrencyWithSeparators formats a value with thousand separators and fixed decimals.
// Uses locale-aware thousand and decimal separators.
func (f Formatter) formatCurrencyWithSeparators(value decimal.Decimal, decimals int) string {
	str := value.StringFixed(int32(decimals))
	parts := strings.Split(str, ".")
	intPart := f.insertGroupSeparators(parts[0])
	if len(parts) > 1 && decimals > 0 {
		return intPart + f.cfg.DecimalSep + parts[1]
	}
	return intPart
}

// insertGroupSeparators inserts locale-specific thousand separators into a digit string.
// Skips insertion for pathological strings exceeding maxSeparatorInputLen.
func (f Formatter) insertGroupSeparators(digits string) string {
	n := len(digits)
	if n <= 3 || n > maxSeparatorInputLen {
		return digits
	}

	var b strings.Builder
	b.Grow(n + (n/3)*len(f.cfg.ThousandSep))
	remainder := n % 3
	if remainder > 0 {
		b.WriteString(digits[:remainder])
		if n > remainder {
			b.WriteString(f.cfg.ThousandSep)
		}
	}
	for i := remainder; i < n; i += 3 {
		b.WriteString(digits[i : i+3])
		if i+3 < n {
			b.WriteString(f.cfg.ThousandSep)
		}
	}
	return b.String()
}

// localizeDecimal replaces "." with the locale's decimal separator.
// This is a simple string replacement suitable for numbers already formatted
// by fmt.Sprintf or decimal.StringFixed (which always use ".").
func (f Formatter) localizeDecimal(s string) string {
	if f.cfg.DecimalSep == "." {
		return s
	}
	return strings.Replace(s, ".", f.cfg.DecimalSep, 1)
}
