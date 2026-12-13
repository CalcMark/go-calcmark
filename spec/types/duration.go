package types

import (
	"fmt"

	"github.com/shopspring/decimal"
)

// Duration represents a time duration with a specific unit.
// Supports: days, hours, minutes, seconds, weeks, months, years.
type Duration struct {
	Value decimal.Decimal
	Unit  string // "days", "hours", "minutes", "seconds", "weeks", "months", "years"
}

// Calendar basis for scalar time conversions. A year is 365 days and a
// month is exactly one twelfth of a year (730 hours), so 12 months always
// make a year and 3 months a quarter. This basis applies only to unit
// conversions and rates ("$389/mo in year"); adding months or years to a
// date is calendar arithmetic and uses the Go time package instead.
const (
	secondsPerDay     = 86400
	secondsPerWeek    = 7 * secondsPerDay
	secondsPerYear    = 365 * secondsPerDay
	secondsPerMonth   = secondsPerYear / 12 // 2,628,000 s = 730 h
	secondsPerQuarter = secondsPerYear / 4  // 7,884,000 s = 3 months
)

// DurationToSeconds provides whole-second conversion factors for the
// duration units (see the calendar basis above). Sub-second units live in
// durationToSecondsDecimal only.
var DurationToSeconds = map[string]int64{
	"second":   1,
	"seconds":  1,
	"minute":   60,
	"minutes":  60,
	"hour":     3600,
	"hours":    3600,
	"day":      secondsPerDay,
	"days":     secondsPerDay,
	"week":     secondsPerWeek,
	"weeks":    secondsPerWeek,
	"month":    secondsPerMonth,
	"months":   secondsPerMonth,
	"quarter":  secondsPerQuarter,
	"quarters": secondsPerQuarter,
	"year":     secondsPerYear,
	"years":    secondsPerYear,
}

// durationToSecondsDecimal is the single source of truth for duration
// conversion factors, including sub-second units. Every other table of
// time factors in the codebase must derive from it (see DurationUnitSeconds).
var durationToSecondsDecimal = buildDurationFactors()

func buildDurationFactors() map[string]decimal.Decimal {
	m := map[string]decimal.Decimal{
		"nanosecond":   decimal.New(1, -9),
		"nanoseconds":  decimal.New(1, -9),
		"microsecond":  decimal.New(1, -6),
		"microseconds": decimal.New(1, -6),
		"millisecond":  decimal.New(1, -3),
		"milliseconds": decimal.New(1, -3),
	}
	for unit, secs := range DurationToSeconds {
		m[unit] = decimal.NewFromInt(secs)
	}
	return m
}

// DurationUnitSeconds returns the number of seconds in one of the given
// duration unit ("hour", "months", ...). The second result is false for
// anything that is not a duration unit.
func DurationUnitSeconds(unit string) (decimal.Decimal, bool) {
	f, ok := durationToSecondsDecimal[unit]
	return f, ok
}

// IsValidDurationUnit checks if the unit is a valid duration unit.
func IsValidDurationUnit(unit string) bool {
	_, ok := durationToSecondsDecimal[unit]
	return ok
}

// NewDuration creates a new Duration with the given value and unit.
func NewDuration(value decimal.Decimal, unit string) (*Duration, error) {
	// Validate unit using the decimal map (includes milliseconds)
	if !IsValidDurationUnit(unit) {
		return nil, fmt.Errorf("invalid duration unit: %s", unit)
	}

	return &Duration{
		Value: value,
		Unit:  unit,
	}, nil
}

// NewDurationFromString creates a Duration from string value and unit.
func NewDurationFromString(s string, unit string) (*Duration, error) {
	value, err := decimal.NewFromString(s)
	if err != nil {
		return nil, err
	}
	return NewDuration(value, unit)
}

// String returns the string representation.
func (d *Duration) String() string {
	return fmt.Sprintf("%s %s", d.Value.String(), d.Unit)
}

// ToSeconds converts the duration to seconds.
// Months and years use the calendar basis above (year = 365 days, month = year/12).
func (d *Duration) ToSeconds() decimal.Decimal {
	factor := durationToSecondsDecimal[d.Unit]
	return d.Value.Mul(factor)
}

// Convert converts the duration to a different unit.
func (d *Duration) Convert(targetUnit string) (*Duration, error) {
	// Validate target unit
	if !IsValidDurationUnit(targetUnit) {
		return nil, fmt.Errorf("invalid duration unit: %s", targetUnit)
	}

	// Convert to seconds, then to target unit
	seconds := d.ToSeconds()
	targetFactor := durationToSecondsDecimal[targetUnit]
	newValue := seconds.Div(targetFactor)

	return &Duration{
		Value: newValue,
		Unit:  targetUnit,
	}, nil
}
