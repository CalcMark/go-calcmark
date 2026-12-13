package calcmark

import (
	"strings"
	"testing"
)

// "N% off" means the price after the discount. Usability study HOME-05:
// `b_total * 10% off` showed $200 (the discount) for a $2,000 total, read
// as a custom unit named "off".
func TestPercentOff_IsThePriceAfterTheDiscount(t *testing.T) {
	cases := []struct{ src, want string }{
		{"10% off $200", "180"},
		{"10% off of $200", "180"},
		{"price = $200\n10% off price", "180"},
		{"price = $200\nprice * 10% off", "180"},
		{"price = $200\nprice - 10% off", "180"},
		{"$200 * 25% off", "150"},
		{"12.5% off 80", "70"},
		{"100% off $50", "0"},
		{"0% off $50", "50"},
		{"10% OFF $200", "180"},
		// Like "10% of", the base is the rest of the expression.
		{"10% off $200 + $100", "270"},
		{"(10% off $200) + $100", "280"},
		{"sale = 10% off $200\nsale * 2", "360"},
		{"discount = 15%\ndiscount off $100", "85"},
	}
	for _, c := range cases {
		t.Run(strings.ReplaceAll(c.src, "\n", "; "), func(t *testing.T) {
			got := numericOf(t, evalLast(t, c.src))
			assertNear(t, c.src, got, c.want)
		})
	}
}

// The discounted value keeps the base's type: money stays money.
func TestPercentOff_KeepsTheBaseType(t *testing.T) {
	v := evalLast(t, "10% off $200")
	if !strings.Contains(v.String(), "$") {
		t.Errorf("10%% off $200 = %s, want dollars", v)
	}
	q := evalLast(t, "20% off 50 kg")
	if !strings.Contains(q.String(), "kg") {
		t.Errorf("20%% off 50 kg = %s, want kg", q)
	}
}

// Readings that have no sensible answer fail with a fix instead of
// inventing a unit called "off".
func TestPercentOff_Errors(t *testing.T) {
	cases := []struct{ src, wantInError string }{
		{"10% off", "10% off price"},
		{"x = 10% off", "10% off price"},
		{"$200 + 10% off", "price - 10%"},
		{"$200 / 10% off", "price - 10%"},
	}
	for _, c := range cases {
		t.Run(c.src, func(t *testing.T) {
			_, err := Eval(c.src)
			if err == nil {
				t.Fatalf("Eval(%q) succeeded, want an error", c.src)
			}
			if !strings.Contains(err.Error(), c.wantInError) {
				t.Errorf("error %q should contain %q", err.Error(), c.wantInError)
			}
		})
	}
}

// "off" is only special straight after a percentage.
func TestPercentOff_OffElsewhereIsUnchanged(t *testing.T) {
	for _, src := range []string{"10% of 200", "5 off", "$100 - 20%"} {
		t.Run(src, func(t *testing.T) {
			if _, err := Eval(src); err != nil {
				t.Errorf("Eval(%q) error: %v", src, err)
			}
		})
	}
}

// Corner cases pinned so later changes are deliberate.
func TestPercentOff_CornerCases(t *testing.T) {
	cases := []struct{ src, want string }{
		{"20% off 50kg", "40"},
		{"20% off 1k", "800"},
		{"50% off 1/2", "0.25"},
		{"10% off (20 + 80)", "90"},
		{"total = $1,000\ntotal - 10% off", "900"},
		// The trailing form takes the whole left operand at its precedence.
		{"$100 + $100 * 10% off", "190"},
		{"total = 10% off $500 * 2", "900"},
	}
	for _, c := range cases {
		t.Run(strings.ReplaceAll(c.src, "\n", "; "), func(t *testing.T) {
			got := numericOf(t, evalLast(t, c.src))
			assertNear(t, c.src, got, c.want)
		})
	}

	errs := []struct{ src, wantInError string }{
		{"rate = 0.15\nrate off $100", "needs a percentage"},
		{"10% off\n$5", "10% off price"},
	}
	for _, c := range errs {
		t.Run(strings.ReplaceAll(c.src, "\n", "; "), func(t *testing.T) {
			_, err := Eval(c.src)
			if err == nil || !strings.Contains(err.Error(), c.wantInError) {
				t.Errorf("Eval(%q) error = %v, want it to contain %q", c.src, err, c.wantInError)
			}
		})
	}
}
