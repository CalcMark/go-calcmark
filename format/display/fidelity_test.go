package display

import (
	"testing"

	"github.com/CalcMark/go-calcmark/v2/spec/types"
	"github.com/shopspring/decimal"
)

// Display fidelity (usability study 2026-12-12, EDIT-02, STU-16/17,
// HOME-18/38, SYS-26, BIZ-27): a result must not hide the digits a reader
// typed or cares about. Plain numbers below a million are shown in full with
// group separators and at least four significant figures; tiny and huge
// magnitudes use e-notation that can be typed back in; money keeps sub-cent
// prices visible.

func num(s string) *types.Number {
	return &types.Number{Value: decimal.RequireFromString(s)}
}

func TestFidelity_PlainNumbers(t *testing.T) {
	f := DefaultFormatter()
	cases := []struct{ in, want string }{
		{"5024.97", "5,024.97"},     // was 5.03K: wrong rounding and hidden digits
		{"16.47", "16.47"},          // was 16.5
		{"412.5", "412.5"},          // was 413
		{"1950", "1,950"},           // was 1.95K
		{"1024", "1,024"},           // was 1.02K
		{"1104", "1,104"},           // was 1.1K
		{"1.008", "1.008"},          // was 1.01
		{"1.998", "1.998"},          // was 2
		{"0.7286", "0.7286"},        // unchanged
		{"3.14159265", "3.142"},     // four significant figures
		{"113.0973355", "113.1"},    // computed values stay readable
		{"19.2093", "19.21"},        // two decimals at least
		{"0.333333333", "0.3333"},   // repeating decimal
		{"0.001234", "0.001234"},    // small but not tiny
		{"42", "42"},                // integers stay plain
		{"999999", "999,999"},       // just below a million
		{"-5024.97", "-5,024.97"},   // sign before the digits
		{"-273.15", "-273.15"},      // no stray separator after the sign
		{"0", "0"},                  // zero
		{"1000000", "1M"},           // a million and up keep the compact form
		{"2350000", "2.35M"},        // with up to three significant decimals
		{"1234567", "1.235M"},       // not rounded to 1.23M
		{"6.022e23", "6.022e23"},    // was 602200000000T
		{"1.6e-19", "1.6e-19"},      // was 0
		{"0.00002", "2e-5"},         // tiny values never collapse to 0
		{"-0.00002", "-2e-5"},       // negative tiny values too
		{"1e15", "1e15"},            // a quadrillion and up use e-notation
		{"23300000000000", "23.3T"}, // trillions keep the T suffix
	}
	for _, c := range cases {
		t.Run(c.in, func(t *testing.T) {
			if got := f.Format(num(c.in)); got != c.want {
				t.Errorf("Format(%s) = %q, want %q", c.in, got, c.want)
			}
		})
	}
}

func TestFidelity_Money(t *testing.T) {
	f := DefaultFormatter()
	usd := func(s string) *types.Currency {
		return &types.Currency{Value: decimal.RequireFromString(s), Symbol: "$", Code: "USD"}
	}
	cases := []struct{ in, want string }{
		{"0.008", "$0.008"},   // was $0.01: a per-minute price must stay visible
		{"0.0085", "$0.0085"}, // two significant figures below a cent
		{"0.34", "$0.34"},     // ordinary cents unchanged
		{"0.5", "$0.50"},      // cents always show two places
		{"5024.97", "$5,024.97"},
		{"1489.2", "$1,489.20"},
		{"-12.5", "-$12.50"},
		{"0", "$0.00"},
		{"2500000", "$2,500,000.00"}, // money is shown in full
	}
	for _, c := range cases {
		t.Run(c.in, func(t *testing.T) {
			if got := f.Format(usd(c.in)); got != c.want {
				t.Errorf("Format($%s) = %q, want %q", c.in, got, c.want)
			}
		})
	}
}

func TestFidelity_QuantitiesAndDurations(t *testing.T) {
	f := DefaultFormatter()
	cases := []struct {
		v    types.Type
		want string
	}{
		{&types.Duration{Value: decimal.RequireFromString("16.47"), Unit: "hours"}, "16.47 hours"},
		{&types.Duration{Value: decimal.RequireFromString("1.6666667"), Unit: "hours"}, "1.667 hours"},
		{&types.Quantity{Value: decimal.RequireFromString("16.47"), Unit: "kg"}, "16.47 kg"},
		{&types.Quantity{Value: decimal.RequireFromString("1.008"), Unit: "g"}, "1.008 g"},
	}
	for _, c := range cases {
		if got := f.Format(c.v); got != c.want {
			t.Errorf("Format(%v) = %q, want %q", c.v, got, c.want)
		}
	}
}

// Locale separators still apply to the full form.
func TestFidelity_LocaleSeparators(t *testing.T) {
	cfg, err := NewConfig("de-DE")
	if err != nil {
		t.Fatal(err)
	}
	f := NewFormatter(cfg)
	if got := f.Format(num("5024.97")); got != "5.024,97" {
		t.Errorf("de-DE Format(5024.97) = %q, want %q", got, "5.024,97")
	}
}

// Percentages keep the precision a reader typed (8.25%, not 8.3%).
func TestFidelity_Percentages(t *testing.T) {
	f := DefaultFormatter()
	cases := []struct{ in, want string }{
		{"0.0825", "8.25%"},
		{"0.125", "12.5%"},
		{"0.333333333", "33.33%"},
		{"0.10", "10%"},
		{"0.0005", "0.05%"},
		{"0.07345678", "7.35%"},
		{"0.000123", "0.0123%"},
		{"1.5", "150%"},
	}
	for _, c := range cases {
		p := &types.Percentage{Value: decimal.RequireFromString(c.in)}
		if got := f.Format(p); got != c.want {
			t.Errorf("Format(%s as percent) = %q, want %q", c.in, got, c.want)
		}
	}
}

// A negative value in an explicit conversion has no stray separator.
func TestFidelity_NegativeExplicit(t *testing.T) {
	f := DefaultFormatter()
	q := &types.Quantity{Value: decimal.RequireFromString("-273.15"), Unit: "C", IsExplicit: true}
	if got := f.Format(q); got != "-273.15 C" {
		t.Errorf("Format(-273.15 C explicit) = %q, want %q", got, "-273.15 C")
	}
	q = &types.Quantity{Value: decimal.RequireFromString("-1500"), Unit: "m", IsExplicit: true}
	if got := f.Format(q); got != "-1,500 m" {
		t.Errorf("Format(-1500 m explicit) = %q, want %q", got, "-1,500 m")
	}
}
