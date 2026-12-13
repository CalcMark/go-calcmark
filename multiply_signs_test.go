package calcmark

import (
	"strings"
	"testing"
)

// People write x, × and ÷ for arithmetic in notes. Usability study:
// `catering = $35/person x 18 people` and `contractor = $95/hr x 40 hrs`
// silently stayed prose; `12 ÷ 4` vanished; `3 × 4` said "unknown
// operator: ×".
func TestMultiplySigns(t *testing.T) {
	cases := []struct{ src, want string }{
		{"3 x 4", "12"},
		{"3 X 4", "12"},
		{"3 × 4", "12"},
		{"3×4", "12"},
		{"12 ÷ 4", "3"},
		{"12÷4", "3"},
		{"$35 x 18", "630"},
		{"35 USD x 18", "630"},
		{"(2 + 1) x 4", "12"},
		{"50% x 200", "100"},
		{"1.5k x 2", "3000"},
		{"price = $35\nprice x 18", "630"},
		{"$95/hr x 40 hours", "3800"},
		{"2 x 3 x 4", "24"},
		{"10 ÷ 4 x 2", "5"},
		{"3 x $5", "15"},
		{"3 x (4 + 1)", "15"},
		{"3 x .5", "1.5"},
	}
	for _, c := range cases {
		t.Run(strings.ReplaceAll(c.src, "\n", "; "), func(t *testing.T) {
			got := numericOf(t, evalLast(t, c.src))
			assertNear(t, c.src, got, c.want)
		})
	}
}

// x stays a name and a unit where multiply makes no sense.
func TestLetterXIsStillANameOrUnit(t *testing.T) {
	cases := []struct{ src, want string }{
		{"x = 5\nx * 2", "10"},
		{"x = 5\n2 * x", "10"},
		{"x = 5\nx + x", "10"},
		{"x = 5\ny = x", "5"},
		{"x = 5\nx", "5"},
		{"x = 3\nx x 4", "12"}, // the middle x is between two values
	}
	for _, c := range cases {
		t.Run(strings.ReplaceAll(c.src, "\n", "; "), func(t *testing.T) {
			got := numericOf(t, evalLast(t, c.src))
			assertNear(t, c.src, got, c.want)
		})
	}
	// "5 x" with nothing after it is not multiplication.
	v := evalLast(t, "5 x")
	if !strings.Contains(v.String(), "x") {
		t.Errorf("5 x = %s, want the custom unit x", v)
	}
}
