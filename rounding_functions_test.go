package calcmark

import (
	"strings"
	"testing"

	"github.com/CalcMark/go-calcmark/v2/format/display"
)

// Usability study: people reached for round(), ceil() and floor() to get
// whole servers, people or boxes, and abs() for differences, and all four
// were unknown functions. They keep the value's unit or currency.
func TestRoundingFunctions(t *testing.T) {
	cases := []struct{ src, want string }{
		// round: half away from zero, optional decimal places.
		{"round(3.5)", "4"},
		{"round(2.5)", "3"},
		{"round(-2.5)", "-3"},
		{"round(3.14159, 2)", "3.14"},
		{"round(1234.5, -2)", "1,200"},
		{"round(3.456 kg)", "3 kg"},
		{"round(3.456 kg, 1)", "3.5 kg"},
		{"round($12.345, 2)", "$12.35"},
		{"round($1234.56)", "$1,235.00"},
		{"round(2.6 hours)", "3 hours"},
		{"round(12.345%)", "12%"},
		{"round(1.5k)", "1,500"},
		{"round(1.5k, -3)", "2,000"},
		// ceil and floor.
		{"ceil(1700 / 300)", "6"},
		{"ceil(2.1)", "3"},
		{"ceil(-2.1)", "-2"},
		{"floor(7.9 m)", "7 m"},
		{"floor(-7.1)", "-8"},
		{"ceil(2.341, 2)", "2.35"},
		{"floor($19.99)", "$19.00"},
		{"ceiling(4.2)", "5"},
		// abs.
		{"abs(-5)", "5"},
		{"abs(-5 kg)", "5 kg"},
		{"abs($100 - $250)", "$150.00"},
		{"abs(3)", "3"},
		// Composed with the rest of the language.
		{"servers = ceil(1700 / 300)\nservers * $40", "$240.00"},
		{"round(10 kg / 3, 1)", "3.3 kg"},
	}
	for _, c := range cases {
		t.Run(c.src, func(t *testing.T) {
			if got := display.Format(evalLast(t, c.src)); got != c.want {
				t.Errorf("%s = %q, want %q", c.src, got, c.want)
			}
		})
	}
}

func TestRoundingFunctionErrors(t *testing.T) {
	cases := []struct{ src, want string }{
		{"round()", "round"},
		{"round(1, 2, 3)", "round"},
		{"round(1.5, 0.5)", "whole number"},
		{"abs(1, 2)", "abs"},
		{"round(today)", "round"},
	}
	for _, c := range cases {
		t.Run(c.src, func(t *testing.T) {
			_, err := Eval(c.src)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("Eval(%q) error = %v, want one mentioning %q", c.src, err, c.want)
			}
		})
	}
}

// A variable may still be called round: only a call with parentheses is
// the function.
func TestRoundingNamesStayUsableAsVariables(t *testing.T) {
	v := evalLast(t, "round = 3\nround * 2")
	assertNear(t, "round * 2", numericOf(t, v), "6")
}
