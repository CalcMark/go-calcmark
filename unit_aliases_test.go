package calcmark

import (
	"strings"
	"testing"

	"github.com/CalcMark/go-calcmark/v2/format/display"
)

// Usability study: "5 km in m" read m as minutes, "90 s in minutes" and
// "3 h in min" failed because s and h were not time units, and "sqft"
// was unknown. A conversion target now takes the reading that fits the
// value: m is metres for a length and minutes for a duration.
func TestUnitAliasesConvert(t *testing.T) {
	cases := []struct{ src, want string }{
		// m after a length is metres.
		{"5 km in m", "5000"},
		{"100 cm in m", "1"},
		{"3 ft in m", "0.9144"},
		{"5 km as m", "5000"},
		// m after a duration is still minutes.
		{"1 hour in m", "60"},
		{"2 hours as m", "120"},
		{"Q1 in m", "129600"}, // 90 days in minutes
		// s and h are seconds and hours.
		{"90 s in minutes", "1.5"},
		{"90 s", "90"},
		{"3 h in min", "180"},
		{"1.5 h in minutes", "90"},
		{"2 h + 30 min", "2.5"},
		{"1 hour in s", "3600"},
		{"1 day in h", "24"},
		// Square feet spelled as one word.
		{"200 sqft in m2", "18.58"},
		{"10 sqm in sqft", "107.64"},
		// Unchanged neighbours.
		{"5 ms in seconds", "0.005"},
		{"5 min in seconds", "300"},
		{"3 m + 2 m", "5"},
		{"10 m/s in km/h", "36"},
	}
	for _, c := range cases {
		t.Run(c.src, func(t *testing.T) {
			got := numericOf(t, evalLast(t, c.src))
			assertNear(t, c.src, got, c.want)
		})
	}
}

// The value keeps the reading the target implies, so display names it.
func TestUnitAliasesDisplay(t *testing.T) {
	cases := []struct{ src, want string }{
		{"5 km in m", "5,000 m"},
		{"1 hour in m", "60 minutes"},
		{"90 s", "90 seconds"},
		{"3 h", "3 hours"},
		{"2 hours", "2 hours"},
		{"1 h", "1 hour"},
	}
	for _, c := range cases {
		t.Run(c.src, func(t *testing.T) {
			if got := display.Format(evalLast(t, c.src)); got != c.want {
				t.Errorf("%s displays %q, want %q", c.src, got, c.want)
			}
		})
	}
}

// Single letters stay usable as variable names.
func TestUnitAliasesLeaveVariablesAlone(t *testing.T) {
	cases := []struct{ src, want string }{
		{"s = 5\ns * 2", "10"},
		{"h = 2\n3 * h", "6"},
		{"m = 4\nm + 1", "5"},
		{"sqft = 3\nsqft * 2", "6"},
	}
	for _, c := range cases {
		t.Run(c.src, func(t *testing.T) {
			got := numericOf(t, evalLast(t, c.src))
			assertNear(t, c.src, got, c.want)
		})
	}
}

// Variables beat units for time words too: with h defined, "3 h" is the
// same ambiguity as "3x" and says how to multiply instead of silently
// meaning three hours.
func TestTimeUnitNamingAVariableIsAmbiguous(t *testing.T) {
	cases := []struct{ src, want string }{
		{"h = 2\nlength = 3 h", "write 3 * h"},
		{"s = 10\ny = 3s", "write 3 * s"},
		{"min = 2\nmore = 5 min", "write 5 * min"},
	}
	for _, c := range cases {
		t.Run(c.src, func(t *testing.T) {
			_, err := Eval(c.src)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("Eval(%q) error = %v, want one containing %q", c.src, err, c.want)
			}
		})
	}
	// Without the variable, or with a different one, the time unit stands.
	for _, src := range []string{"3 h", "x = 2\n3 h", "h = 2\n3 hours", "s = 1\n2 hours and 5 s"} {
		if _, err := Eval(src); err != nil {
			t.Errorf("Eval(%q) error: %v", src, err)
		}
	}
}
