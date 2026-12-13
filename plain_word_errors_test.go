package calcmark

import (
	"regexp"
	"strings"
	"testing"
)

// Error messages are read by people who never saw the Go source. They must
// never show Go type names, pointer markers or fmt verb failures.
// Usability study: "unsupported comparison: *types.Currency < *types.Number"
// (EDIT-16), "cannot take percentage of *types.Percentage" (HOME-36),
// "got *types.Rate" (STU), "cannot subtract *types.Period and date" (BIZ-20).
var internalLeak = regexp.MustCompile(`\*?\b(types|ast|decimal|interpreter)\.[A-Z]|%!|\bnil\b|<nil>`)

func TestErrorsNeverShowInternalNames(t *testing.T) {
	failing := []string{
		"total = $4680\ntotal < 5k",
		"runway = 18 months\nrunway >= 18 months and 5",
		"50% of 50%",
		"3 m/s/s",
		"Q3 2027 - today",
		"annual = $1000/month\nannual2 = $5000\nannual <= annual2",
		"not 5",
		"true + 1",
		"true and 5",
		"5 apples < 3 days",
		"today < 5",
		"-today",
		"(5 > 3) * 2",
		"10% of today",
		"today in km",
		"today as napkin",
		"today as precise",
		"avg(today, 2)",
		"compound($1000, today, 5)",
		"end of 5",
		"start of $3",
		"(today) kg",
	}
	for _, src := range failing {
		t.Run(strings.ReplaceAll(src, "\n", "; "), func(t *testing.T) {
			_, err := Eval(src)
			if err == nil {
				t.Skipf("%q evaluates now; nothing to check", src)
			}
			if m := internalLeak.FindString(err.Error()); m != "" {
				t.Errorf("error for %q shows internal name %q: %v", src, m, err)
			}
		})
	}
}

// A failed comparison says what each side is in plain words and how to
// make them comparable.
func TestComparisonErrorsNameBothSidesAndAFix(t *testing.T) {
	_, err := Eval("total = $4680\ntotal < 5k")
	if err == nil {
		t.Fatal("want an error comparing money with a plain number")
	}
	msg := err.Error()
	for _, want := range []string{"$4,680", "5,000", "$5k"} {
		if !strings.Contains(msg, want) {
			t.Errorf("error %q should mention %q", msg, want)
		}
	}
}

// The verb in an error matches the operator typed. Study STU: "3 pm + 2"
// style lines said "cannot multiply" for a "+".
func TestErrorVerbMatchesTheOperator(t *testing.T) {
	cases := []struct{ src, verb string }{
		{"5 apples + 2 hours", "add"},
		{"5 apples - 2 hours", "subtract"},
		{"5 apples * 2 hours", "multiply"},
	}
	for _, c := range cases {
		t.Run(c.src, func(t *testing.T) {
			_, err := Eval(c.src)
			if err == nil {
				t.Fatalf("Eval(%q) succeeded, want an error", c.src)
			}
			if !strings.Contains(err.Error(), c.verb) {
				t.Errorf("error for %q should say %q: %v", c.src, c.verb, err)
			}
			for _, wrong := range []string{"add", "subtract", "multiply"} {
				if wrong != c.verb && strings.Contains(err.Error(), "cannot "+wrong) {
					t.Errorf("error for %q says %q: %v", c.src, wrong, err)
				}
			}
		})
	}
}
