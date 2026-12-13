package display

import (
	"testing"

	"github.com/CalcMark/go-calcmark/v2/spec/types"
	"github.com/shopspring/decimal"
)

// Usability study: "2 hours" displayed as "2 hour" and "5 hrs in min" as
// "300 minute". A duration reads in the plural unless its value is exactly
// one, whichever spelling the model carries.
func TestFormatDurationPlural(t *testing.T) {
	cases := []struct {
		value, unit, want string
	}{
		{"2", "hour", "2 hours"},
		{"1", "hour", "1 hour"},
		{"1", "hours", "1 hour"},
		{"2", "hours", "2 hours"},
		{"0", "day", "0 days"},
		{"0.5", "day", "0.5 days"},
		{"-1", "day", "-1 day"},
		{"1.0", "week", "1 week"},
		{"300", "minute", "300 minutes"},
		{"10000", "millisecond", "10,000 milliseconds"},
		{"3", "quarter", "3 quarters"},
		{"2", "year", "2 years"},
		{"2", "month", "2 months"},
		{"1", "second", "1 second"},
		{"45", "nanosecond", "45 nanoseconds"},
		{"7", "microsecond", "7 microseconds"},
	}
	for _, c := range cases {
		d := &types.Duration{Value: decimal.RequireFromString(c.value), Unit: c.unit}
		if got := FormatDuration(d); got != c.want {
			t.Errorf("FormatDuration(%s %s) = %q, want %q", c.value, c.unit, got, c.want)
		}
	}
}
