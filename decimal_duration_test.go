package calcmark

import (
	"strings"
	"testing"

	"github.com/CalcMark/go-calcmark/v2/spec/types"
)

// A duration written with a decimal value ("3.5 hours") must behave exactly
// like one written with a whole value ("3 hours"): convert, add, and act as
// the period of a rate.

func TestDecimalDuration_IsADuration(t *testing.T) {
	for _, src := range []string{"3.5 hours", "0.5 days", ".5 days", "2.5 years", "1.25 weeks", "0.75 minutes", "1.5 months"} {
		t.Run(src, func(t *testing.T) {
			v := evalLast(t, src)
			if _, ok := v.(*types.Duration); !ok {
				t.Fatalf("%s evaluated to %s (%T), want a duration", src, v, v)
			}
		})
	}
}

func TestDecimalDuration_Converts(t *testing.T) {
	cases := []struct{ src, want string }{
		{"3.5 hours in minutes", "210"},
		{"2.5 hours in minutes", "150"},
		{"0.5 days in hours", "12"},
		{".5 days in hours", "12"},
		{"2.5 years in months", "30"},
		{"1.5 weeks in days", "10.5"},
		{"90 minutes in hours", "1.5"},
	}
	for _, c := range cases {
		t.Run(c.src, func(t *testing.T) {
			assertNear(t, c.src, numericOf(t, evalLast(t, c.src)), c.want)
		})
	}
}

func TestDecimalDuration_Adds(t *testing.T) {
	cases := []struct{ src, want string }{
		{"(1.5 hours + 10 minutes) in minutes", "100"},
		{"(10 minutes + 1.5 hours) in minutes", "100"},
		{"(2.5 hours - 30 minutes) in hours", "2"},
		{"(1.5 days + 12 hours) in days", "2"},
	}
	for _, c := range cases {
		t.Run(c.src, func(t *testing.T) {
			assertNear(t, c.src, numericOf(t, evalLast(t, c.src)), c.want)
		})
	}
}

func TestDecimalDuration_WorksWithRates(t *testing.T) {
	cases := []struct{ src, want string }{
		{"$85/hr * 7.5 hours", "637.50"},
		{"$25/hour * 3.5 hours", "87.50"},
		{"$1200/month * 1.5 months", "1800"},
	}
	for _, c := range cases {
		t.Run(c.src, func(t *testing.T) {
			assertNear(t, c.src, numericOf(t, evalLast(t, c.src)), c.want)
		})
	}
}

// Adding a fractional calendar amount to a date has no single right answer
// (months differ in length), so it must fail loudly rather than silently drop
// the fraction.
func TestDecimalDuration_FractionalCalendarAmountOnDateIsAnError(t *testing.T) {
	for _, src := range []string{
		"Jan 1 2027 + 1.5 months",
		"Jan 1 2027 + 2.5 years",
		"Jan 1 2027 + 1.5 days",
		"Jan 1 2027 + 0.5 weeks",
		"runway = 13.5 months\nJan 1 2027 + runway",
	} {
		t.Run(src, func(t *testing.T) {
			_, err := Eval(src)
			if err == nil {
				t.Fatalf("Eval(%q) succeeded, want an error about a fractional amount", src)
			}
			if !strings.Contains(err.Error(), "whole") {
				t.Errorf("error %q should tell the reader to use a whole amount", err.Error())
			}
		})
	}
}

// Whole amounts keep working through the same path.
func TestDecimalDuration_WholeAmountsOnDatesStillWork(t *testing.T) {
	cases := []struct{ src, want string }{
		{"Jan 1 2027 + 2.0 months", "2027-03-01"},
		{"Jan 1 2027 + 14 days", "2027-01-15"},
		{"runway = 27 months / 2\nJan 1 2027 + 13 months", "2028-02-01"},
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

// Sub-day amounts on a date with a time are exact.
func TestDecimalDuration_SubDayOnDateTimeIsExact(t *testing.T) {
	cases := []struct{ src, want string }{
		{"Jan 1 2027 + 1.5 hours", "2027-01-01 01:30:00"},
		{"Jan 1 2027 + 2.25 minutes", "2027-01-01 00:02:15"},
		{"Jan 1 2027 + 3 hours", "2027-01-01 03:00:00"},
	}
	for _, c := range cases {
		t.Run(c.src, func(t *testing.T) {
			v := evalLast(t, c.src)
			d, ok := v.(*types.Date)
			if !ok {
				t.Fatalf("%s = %s (%T), want a date-time", c.src, v, v)
			}
			if got := d.Time.Format("2006-01-02 15:04:05"); got != c.want {
				t.Errorf("%s = %s, want %s", c.src, got, c.want)
			}
		})
	}
}
