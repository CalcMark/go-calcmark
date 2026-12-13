package calcmark

import (
	"strings"
	"testing"
)

// A leading minus applies after the power, as in standard math notation
// (spreadsheets differ): -3^2 is -(3^2) = -9.
// Usability study STU (students computing -b^2 terms got +9).
func TestLeadingMinusAppliesAfterThePower(t *testing.T) {
	cases := []struct{ src, want string }{
		{"-3^2", "-9"},
		{"-3 ^ 2", "-9"},
		{"x = 3\n-x^2", "-9"},
		{"(-3)^2", "9"},
		{"0 - 3^2", "-9"},
		{"2 * -3^2", "-18"},
		{"-2^3", "-8"},
		{"--3^2", "9"},
		{"+3^2", "9"},
		{"-3^2^2", "-81"},
		{"2^3^2", "512"},
		{"2^-1", "0.5"},
		{"-2^-2", "-0.25"},
		{"2^-1^2", "0.5"},
		{"b = 4\na = 1\nc = 3\nb^2 - 4*a*c", "4"},
		{"b = -4\n-b^2", "-16"},
		{"-3", "-3"},
		{"-3 * 2", "-6"},
		{"5 - -3", "8"},
	}
	for _, c := range cases {
		t.Run(strings.ReplaceAll(c.src, "\n", "; "), func(t *testing.T) {
			got := numericOf(t, evalLast(t, c.src))
			assertNear(t, c.src, got, c.want)
		})
	}
}
