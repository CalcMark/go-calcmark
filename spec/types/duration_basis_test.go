package types

import (
	"testing"

	"github.com/shopspring/decimal"
)

// The scalar calendar basis: 12 months make a year, 3 months a quarter,
// 4 quarters a year, and a year is 365 days.
func TestDurationBasis_UnitsAgree(t *testing.T) {
	sec := func(u string) decimal.Decimal {
		t.Helper()
		f, ok := DurationUnitSeconds(u)
		if !ok {
			t.Fatalf("%s is not a duration unit", u)
		}
		return f
	}
	checks := []struct {
		name string
		a, b decimal.Decimal
	}{
		{"12 months = 1 year", sec("month").Mul(decimal.NewFromInt(12)), sec("year")},
		{"3 months = 1 quarter", sec("month").Mul(decimal.NewFromInt(3)), sec("quarter")},
		{"4 quarters = 1 year", sec("quarter").Mul(decimal.NewFromInt(4)), sec("year")},
		{"1 year = 365 days", sec("day").Mul(decimal.NewFromInt(365)), sec("year")},
		{"1 month = 730 hours", sec("hour").Mul(decimal.NewFromInt(730)), sec("month")},
		{"1 week = 7 days", sec("day").Mul(decimal.NewFromInt(7)), sec("week")},
		{"plural = singular (months)", sec("months"), sec("month")},
		{"plural = singular (quarters)", sec("quarters"), sec("quarter")},
		{"plural = singular (years)", sec("years"), sec("year")},
	}
	for _, c := range checks {
		if !c.a.Equal(c.b) {
			t.Errorf("%s: %s != %s", c.name, c.a, c.b)
		}
	}
}

// The int64 table and the decimal table must never drift apart.
func TestDurationBasis_TablesMatch(t *testing.T) {
	for unit, secs := range DurationToSeconds {
		f, ok := DurationUnitSeconds(unit)
		if !ok {
			t.Errorf("%s missing from the decimal table", unit)
			continue
		}
		if !f.Equal(decimal.NewFromInt(secs)) {
			t.Errorf("%s: decimal %s != int %d", unit, f, secs)
		}
	}
}

func TestDurationBasis_SubSecondUnitsAreExact(t *testing.T) {
	for unit, want := range map[string]string{"millisecond": "0.001", "microsecond": "0.000001", "nanosecond": "0.000000001"} {
		f, _ := DurationUnitSeconds(unit)
		if !f.Equal(decimal.RequireFromString(want)) {
			t.Errorf("%s = %s, want %s", unit, f, want)
		}
	}
}
