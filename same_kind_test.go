package calcmark

import (
	"strings"
	"testing"

	"github.com/CalcMark/go-calcmark/v2/format/display"
	"github.com/CalcMark/go-calcmark/v2/spec/types"
)

// Usability study: "5 kg > 3 kg", "max(2 hours, 90 minutes)" and
// "6 km / 2 km" all failed. Values of the same kind compare after
// converting to one unit, and dividing one by another gives a plain ratio.
func TestSameKindComparisons(t *testing.T) {
	cases := []struct {
		src  string
		want bool
	}{
		{"5 kg > 3 kg", true},
		{"5 kg < 3 kg", false},
		{"5 kg == 5000 g", true},
		{"5 kg != 5000 g", false},
		{"1 km > 500 m", true},
		{"1 km >= 1000 m", true},
		{"999 m >= 1 km", false},
		{"12 inches <= 1 ft", true},
		{"12 inches == 1 ft", true}, // float conversion error must not matter
		{"1 mi == 5280 ft", true},
		{"1 mi > 5280.001 ft", false},
		{"2 hours > 90 minutes", true},
		{"1 day == 24 hours", true},
		{"1 week < 6 days", false},
		{"1 GB > 1 GiB", false},
		{"8 Mb == 1 MB", true},
		{"0 C < 33 F", true}, // 33 F is just above freezing
	}
	for _, c := range cases {
		t.Run(c.src, func(t *testing.T) {
			b, ok := evalLast(t, c.src).(*types.Boolean)
			if !ok {
				t.Fatalf("%s did not give true or false", c.src)
			}
			if b.Value != c.want {
				t.Errorf("%s = %v, want %v", c.src, b.Value, c.want)
			}
		})
	}
}

// Different kinds still refuse, and say which kinds they are.
func TestDifferentKindComparisonsRefuse(t *testing.T) {
	for _, src := range []string{"5 kg > 3 m", "2 hours > 3 kg", "5 kg > 3"} {
		t.Run(src, func(t *testing.T) {
			_, err := Eval(src)
			if err == nil || !strings.Contains(err.Error(), "can't compare") {
				t.Errorf("Eval(%q) error = %v, want a can't-compare error", src, err)
			}
		})
	}
}

// min and max pick by the converted amount. Display then shows the
// winner in its readable unit (3000 g reads as 3 kg).
func TestSameKindMinMax(t *testing.T) {
	cases := []struct{ src, want string }{
		{"max(5 kg, 3 kg)", "5 kg"},
		{"min(5 kg, 3000 g)", "3 kg"},
		{"max(2 hours, 90 minutes)", "2 hours"},
		{"min(2 hours, 90 minutes)", "90 minutes"},
		{"max(1 km, 900 m, 1100 m)", "1.1 km"},
	}
	for _, c := range cases {
		t.Run(c.src, func(t *testing.T) {
			if got := display.Format(evalLast(t, c.src)); got != c.want {
				t.Errorf("%s = %q, want %q", c.src, got, c.want)
			}
		})
	}
}

// Dividing an amount by another of the same kind is a ratio.
func TestSameKindDivisionIsARatio(t *testing.T) {
	cases := []struct{ src, want string }{
		{"6 km / 2 km", "3"},
		{"1 km / 250 m", "4"},
		{"1 GB / 1 MB", "1000"},
		{"2 hours / 30 minutes", "4"},
		{"1 week / 1 day", "7"},
		{"$100 / $20", "5"},
		{"(6 km / 2 km) * 10", "30"},
	}
	for _, c := range cases {
		t.Run(c.src, func(t *testing.T) {
			v := evalLast(t, c.src)
			if _, ok := v.(*types.Number); !ok {
				t.Fatalf("%s = %s, want a plain number", c.src, display.Format(v))
			}
			assertNear(t, c.src, numericOf(t, v), c.want)
		})
	}
	// Different kinds have no plain ratio. (A standard unit divisor gives an
	// amount per unit instead: 6 km / 2 kg = 3 km/kg; see impl/interpreter/ratio_units_test.go.)
	for _, src := range []string{"6 apples / 2 oranges", "$100 / 20 EUR"} {
		if _, err := Eval(src); err == nil {
			t.Errorf("Eval(%q) succeeded, want an error", src)
		}
	}
}

func TestSameUnitFractionDivisionIsExact(t *testing.T) {
	v := evalLast(t, "2/3 cup / 1/3 cup")
	assertNear(t, "2/3 cup / 1/3 cup", numericOf(t, v), "2")
}
