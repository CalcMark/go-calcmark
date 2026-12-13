package calcmark

import (
	"testing"

	"github.com/CalcMark/go-calcmark/v2/spec/types"
	"github.com/shopspring/decimal"
)

// The calendar basis for scalar time conversions: a year is 365 days and a
// month is exactly one twelfth of a year (730 hours), so 12 months always
// make a year and 3 months always make a quarter. Calendar arithmetic on
// dates (`date + 1 month`) is a separate path and must not change.

// numericOf returns the number a reader sees for a value, ignoring its unit.
func numericOf(t *testing.T, v types.Type) decimal.Decimal {
	t.Helper()
	switch x := v.(type) {
	case *types.Rate:
		return x.Amount.Value
	case *types.Duration:
		return x.Value
	default:
		d, err := types.ToDecimal(v)
		if err != nil {
			t.Fatalf("value %s (%T) is not numeric: %v", v, v, err)
		}
		return d
	}
}

func evalLast(t *testing.T, src string) types.Type {
	t.Helper()
	res, err := Eval(src)
	if err != nil {
		t.Fatalf("Eval(%q) error: %v", src, err)
	}
	if res.Value == nil {
		t.Fatalf("Eval(%q) produced no value", src)
	}
	return res.Value
}

func assertNear(t *testing.T, src string, got decimal.Decimal, want string) {
	t.Helper()
	w := decimal.RequireFromString(want)
	if got.Sub(w).Abs().GreaterThan(decimal.RequireFromString("0.005")) {
		t.Errorf("%s = %s, want %s", src, got.String(), want)
	}
}

func TestCalendarBasis_MonthsAndYearsAgree(t *testing.T) {
	cases := []struct {
		src  string
		want string
	}{
		{"1 year in months", "12"},
		{"12 months in years", "1"},
		{"24 months in years", "2"},
		{"1 quarter in months", "3"},
		{"4 quarters in years", "1"},
		{"1 year in quarters", "4"},
		{"1 month in hours", "730"},
		{"1 year in days", "365"},
		{"1 week in days", "7"},
		{"1 year in hours", "8760"},
		{"6 months in years", "0.5"},
		{"18 months in years", "1.5"},
		{"2.5 years in months", "30"},
	}
	for _, c := range cases {
		t.Run(c.src, func(t *testing.T) {
			assertNear(t, c.src, numericOf(t, evalLast(t, c.src)), c.want)
		})
	}
}

func TestCalendarBasis_MoneyRatesAnnualise(t *testing.T) {
	cases := []struct {
		src  string
		want string
	}{
		{"$389/mo in year", "4668"},
		{"$1650/year in month", "137.50"},
		{"$389/mo * 3 years", "14004"},
		{"$389/mo * 36 months", "14004"},
		{"$100/month * 1 year", "1200"},
		{"$170k/year * 9 months", "127500"},
		{"$120k/year * 1 quarter", "30000"},
		{"$0.34/hr * 1 month", "248.20"},
		{"$30/month in quarter", "90"},
	}
	for _, c := range cases {
		t.Run(c.src, func(t *testing.T) {
			assertNear(t, c.src, numericOf(t, evalLast(t, c.src)), c.want)
		})
	}
}

// Same answer whichever way the reader writes the period.
func TestCalendarBasis_EquivalentFormsMatch(t *testing.T) {
	pairs := [][2]string{
		{"$389/mo * 3 years", "$389/mo * 36 months"},
		{"$389/mo in year", "$389 * 12"},
		{"$1650/year in month", "$1650 / 12"},
		{"$90/quarter in year", "$90 * 4"},
	}
	for _, p := range pairs {
		t.Run(p[0], func(t *testing.T) {
			a := numericOf(t, evalLast(t, p[0]))
			b := numericOf(t, evalLast(t, p[1]))
			assertNear(t, p[0]+" vs "+p[1], a, b.String())
		})
	}
}

// Calendar arithmetic on dates goes through the Go time package and must be
// untouched by the scalar month basis.
func TestCalendarBasis_DateArithmeticUnchanged(t *testing.T) {
	cases := []struct {
		src  string
		want string // display of the resulting date, or day count
	}{
		{"Jan 31 2027 + 1 month", "2027-02-28"},
		{"Jan 31 2028 + 1 month", "2028-02-29"},
		{"Jan 1 2027 + 1 year", "2028-01-01"},
		{"Feb 29 2028 + 1 year", "2029-02-28"},
		{"Mar 31 2027 - 1 month", "2027-02-28"},
		{"Jan 15 2027 + 3 months", "2027-04-15"},
		{"Jan 15 2027 + 12 months", "2028-01-15"},
		// Quarters are three calendar months (previously a silent no-op).
		{"Jan 1 2027 + 1 quarter", "2027-04-01"},
		{"Jan 1 2027 + 2 quarters", "2027-07-01"},
		{"Nov 30 2027 + 1 quarter", "2028-02-29"},
		{"Jan 1 2027 - 1 quarter", "2026-10-01"},
	}
	for _, c := range cases {
		t.Run(c.src, func(t *testing.T) {
			v := evalLast(t, c.src)
			d, ok := v.(*types.Date)
			if !ok {
				t.Fatalf("%s = %s (%T), want a date", c.src, v, v)
			}
			if got := d.Time.Format("2006-01-02"); got != c.want {
				t.Errorf("%s = %s, want %s", c.src, got, c.want)
			}
		})
	}
}

func TestCalendarBasis_DateDifferencesUseRealDays(t *testing.T) {
	cases := []struct {
		src  string
		want string
	}{
		{"Jan 1 2028 - Jan 1 2027", "365"},
		{"Jan 1 2029 - Jan 1 2028", "366"},
		{"Mar 1 2028 - Feb 1 2028", "29"},
		{"(Jan 1 2028 - Jan 1 2027) in months", "12"},
	}
	for _, c := range cases {
		t.Run(c.src, func(t *testing.T) {
			assertNear(t, c.src, numericOf(t, evalLast(t, c.src)), c.want)
		})
	}
}

// The day-based conversions people use for months are fractional now, and
// that is the documented basis.
func TestCalendarBasis_MonthInDaysIsAverageMonth(t *testing.T) {
	v := numericOf(t, evalLast(t, "1 month in days"))
	assertNear(t, "1 month in days", v, "30.42")
	v = numericOf(t, evalLast(t, "30 days in months"))
	assertNear(t, "30 days in months", v, "0.99")
}
