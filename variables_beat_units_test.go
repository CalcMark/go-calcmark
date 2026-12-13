package calcmark

import (
	"strings"
	"testing"
)

// A name the reader defined must never be silently read as a unit.
// Usability study 2026-12-12: with x = 5, "3x + 5" showed "8 x"; with
// s = 10.28, "(95 - average) / s" showed "12.43/s"; with m = 5, "10/m"
// showed "10/min". No warning in any case.

func TestVariablesBeatUnits_DivisionUsesTheVariable(t *testing.T) {
	cases := []struct{ src, want string }{
		{"s = 10\n20 / s", "2"},
		{"s = 10\n20/s", "2"},
		{"average = 82\ns = 10.28\n(95 - average) / s", "1.2646"},
		{"m = 5\n10/m", "2"},
		{"h = 4\n100 / h", "25"},
		{"min = 3\n12/min", "4"},
	}
	for _, c := range cases {
		t.Run(strings.ReplaceAll(c.src, "\n", "; "), func(t *testing.T) {
			got := numericOf(t, evalLast(t, c.src))
			assertNear(t, c.src, got, c.want)
		})
	}
}

// Rates keep working when no variable shadows the unit.
func TestVariablesBeatUnits_RatesStillRatesWithoutAVariable(t *testing.T) {
	for _, src := range []string{"100 MB/s", "$25/h", "60 req/min", "x = 5\n100 MB/s"} {
		t.Run(src, func(t *testing.T) {
			v := evalLast(t, src)
			if !strings.Contains(v.String(), "/") {
				t.Errorf("%q = %s, want a rate", src, v)
			}
		})
	}
}

// A number directly followed by a defined variable is ambiguous: say so and
// show the fix instead of inventing a unit.
func TestVariablesBeatUnits_NumberThenVariableIsAnError(t *testing.T) {
	cases := []struct{ src, wantFix string }{
		{"x = 5\n3x + 5", "3 * x"},
		{"a = 1\nc = 6\nac = a * c\n4ac", "4 * ac"},
		{"rate = 2\n10 rate", "10 * rate"},
	}
	for _, c := range cases {
		t.Run(strings.ReplaceAll(c.src, "\n", "; "), func(t *testing.T) {
			_, err := Eval(c.src)
			if err == nil {
				t.Fatalf("Eval(%q) succeeded, want an error", c.src)
			}
			if !strings.Contains(err.Error(), c.wantFix) {
				t.Errorf("error %q should suggest %q", err.Error(), c.wantFix)
			}
		})
	}
}

// Custom units still work when no variable has that name.
func TestVariablesBeatUnits_CustomUnitsWithoutAVariable(t *testing.T) {
	for _, src := range []string{"25 seats", "3 apples + 2 apples", "x = 5\n10 seats"} {
		t.Run(src, func(t *testing.T) {
			if _, err := Eval(src); err != nil {
				t.Errorf("Eval(%q) error: %v", src, err)
			}
		})
	}
}

// Corner cases around the rule, pinned so later changes are deliberate.
func TestVariablesBeatUnits_CornerCases(t *testing.T) {
	ok := []struct{ src, wantContains string }{
		// "per" is explicit rate wording, even when a variable has the name.
		{"s = 10\n100 MB per s", "/s"},
		// A conversion target is a unit name, never a variable.
		{"meters = 5\n5 km in meters", "5000"},
		// A slash rate whose amount is a duration divides by the variable.
		{"week = 2\n40 hours / week", "20"},
		// A variable defined later does not change an earlier line.
		{"y = 100 MB/s\ns = 10\ny", "/s"},
		// Spaced identifier division was already division.
		{"total = 300\ndays = 3\ntotal / days", "100"},
	}
	for _, c := range ok {
		t.Run(strings.ReplaceAll(c.src, "\n", "; "), func(t *testing.T) {
			v := evalLast(t, c.src)
			if !strings.Contains(v.String(), c.wantContains) {
				t.Errorf("%q = %s, want it to contain %q", c.src, v, c.wantContains)
			}
		})
	}

	errs := []struct{ src, wantFix string }{
		{"x = 5\n3 x", "3 * x"},
		{"m = 5\n10 m", "10 * m"},
		{"x = 5\ny = 2x", "2 * x"},
		{"x = 5\n1.5x", "1.5 * x"},
		{"x = 5\n-3x", "3 * x"},
	}
	for _, c := range errs {
		t.Run(strings.ReplaceAll(c.src, "\n", "; "), func(t *testing.T) {
			_, err := Eval(c.src)
			if err == nil {
				t.Fatalf("Eval(%q) succeeded, want an error", c.src)
			}
			if !strings.Contains(err.Error(), c.wantFix) {
				t.Errorf("error %q should suggest %q", err.Error(), c.wantFix)
			}
		})
	}
}
