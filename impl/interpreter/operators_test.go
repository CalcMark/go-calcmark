package interpreter

import (
	"fmt"
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/CalcMark/go-calcmark/v2/spec/parser"
	"github.com/CalcMark/go-calcmark/v2/spec/types"
	"github.com/shopspring/decimal"
)

// TestSameTypeMulDivErrors verifies that multiplying or dividing same-type
// values (Currency*Currency, Currency/Currency, Quantity*Quantity, Quantity/Quantity,
// Fraction-with-unit * or / Fraction-with-unit) produces a helpful error
// suggesting number() as a workaround.
func TestSameTypeMulDivErrors(t *testing.T) {
	tests := []struct {
		name        string
		left        types.Type
		right       types.Type
		operator    string
		wantErr     bool
		errContains string // substring the error message must contain
	}{
		// Currency * Currency → error
		{
			name:        "Currency * Currency errors",
			left:        cur(100, "$"),
			right:       cur(50, "$"),
			operator:    "*",
			wantErr:     true,
			errContains: "number()",
		},
		// Currency / Currency in one currency → plain ratio (usability study)
		{
			name:     "Currency / Currency is a ratio",
			left:     cur(500, "$"),
			right:    cur(1000, "$"),
			operator: "/",
			wantErr:  false,
		},
		// Quantity * Quantity → error with number() hint
		{
			name:        "Quantity * Quantity errors with number() hint",
			left:        qty(10, "kg"),
			right:       qty(5, "kg"),
			operator:    "*",
			wantErr:     true,
			errContains: "number()",
		},
		// Quantity / Quantity of one kind → plain ratio (usability study)
		{
			name:     "Quantity / Quantity of one kind is a ratio",
			left:     qty(10, "dogs"),
			right:    qty(5, "dogs"),
			operator: "/",
			wantErr:  false,
		},
		// Quantity / standard Quantity of another kind → amount per unit (10 km / 5 kg = 2 km/kg)
		{
			name:     "Quantity / standard Quantity of another kind is a ratio",
			left:     qty(10, "km"),
			right:    qty(5, "kg"),
			operator: "/",
			wantErr:  false,
		},
		// Quantity / custom Quantity of another kind → error
		{
			name:        "Quantity / custom Quantity of another kind errors",
			left:        qty(10, "apples"),
			right:       qty(5, "oranges"),
			operator:    "/",
			wantErr:     true,
			errContains: "measure different things",
		},
		// Fraction-with-unit * Fraction-with-unit → error
		{
			name:        "Fraction-with-unit * Fraction-with-unit errors",
			left:        fracUnit(2, 3, "cup"),
			right:       fracUnit(1, 3, "cup"),
			operator:    "*",
			wantErr:     true,
			errContains: "number()",
		},
		// Fraction-with-unit / same unit → exact ratio
		{
			name:     "Fraction-with-unit / same unit is a ratio",
			left:     fracUnit(2, 3, "cup"),
			right:    fracUnit(1, 3, "cup"),
			operator: "/",
			wantErr:  false,
		},
		// --- Currency synonym: $ and USD are the same currency ---
		// Currency + Currency (mixed symbol/code) → ok
		{
			name:     "Currency $ + USD synonym works",
			left:     cur(100, "$"),
			right:    cur(50, "USD"),
			operator: "+",
			wantErr:  false,
		},
		// Currency - Currency (mixed symbol/code) → ok
		{
			name:     "Currency USD - $ synonym works",
			left:     cur(200, "USD"),
			right:    cur(50, "$"),
			operator: "-",
			wantErr:  false,
		},
		// --- These should STILL work (no error) ---
		// Currency + Currency → ok
		{
			name:     "Currency + Currency still works",
			left:     cur(100, "$"),
			right:    cur(50, "$"),
			operator: "+",
			wantErr:  false,
		},
		// Currency - Currency → ok
		{
			name:     "Currency - Currency still works",
			left:     cur(100, "$"),
			right:    cur(50, "$"),
			operator: "-",
			wantErr:  false,
		},
		// Currency * Number → ok
		{
			name:     "Currency * Number still works",
			left:     cur(100, "$"),
			right:    num(5),
			operator: "*",
			wantErr:  false,
		},
		// Currency / Number → ok
		{
			name:     "Currency / Number still works",
			left:     cur(100, "$"),
			right:    num(5),
			operator: "/",
			wantErr:  false,
		},
		// Quantity * Number → ok
		{
			name:     "Quantity * Number still works",
			left:     qty(10, "kg"),
			right:    num(3),
			operator: "*",
			wantErr:  false,
		},
		// Quantity / Number → ok
		{
			name:     "Quantity / Number still works",
			left:     qty(10, "kg"),
			right:    num(2),
			operator: "/",
			wantErr:  false,
		},
		// Quantity + Quantity → ok
		{
			name:     "Quantity + Quantity still works",
			left:     qty(10, "kg"),
			right:    qty(5, "kg"),
			operator: "+",
			wantErr:  false,
		},
		// Fraction-with-unit + Fraction-with-unit → ok
		{
			name:     "Fraction-with-unit + Fraction-with-unit still works",
			left:     fracUnit(2, 3, "cup"),
			right:    fracUnit(1, 4, "cup"),
			operator: "+",
			wantErr:  false,
		},
		// Dimensionless Fraction * Currency → ok
		{
			name:     "Dimensionless Fraction * Currency still works",
			left:     frac(1, 3),
			right:    cur(200, "$"),
			operator: "*",
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := evalBinaryOperation(tt.left, tt.right, tt.operator)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got result: %v", result)
				}
				if tt.errContains != "" && !strings.Contains(err.Error(), tt.errContains) {
					t.Errorf("error %q should contain %q", err.Error(), tt.errContains)
				}
			} else {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			}
		})
	}
}

// TestAsPercentOf verifies "X as % of Y" produces correct Percentage results
// and proper errors for type mismatches.
func TestAsPercentOf(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		wantValue   string // expected String() output
		wantErr     bool
		errContains string
	}{
		// Same-type Currency → Percentage
		{"$100 as % of $500", "x = $100 as % of $500\n", "20%", false, ""},
		{"$152400 as % of $780000", "x = $152400 as % of $780000\n", "19.53846153846154%", false, ""},

		// Same-type Number → Percentage
		{"30 as % of 100", "x = 30 as % of 100\n", "30%", false, ""},

		// Same-type Quantity → Percentage
		{"10 kg as % of 50 kg", "x = 10 kg as % of 50 kg\n", "20%", false, ""},

		// Duration cross-unit → Percentage (normalized to seconds)
		{"3 hours as % of 1 day", "x = 3 hours as % of 1 day\n", "12.5%", false, ""},

		// "as a % of" variant (natural English article)
		{"as a % of", "x = $100 as a % of $500\n", "20%", false, ""},

		// Error: Currency vs Quantity
		{"currency vs quantity", "x = $100 as % of 50 kg\n", "", true, "both values must be the same type"},

		// Error: Different currencies
		{"$ vs €", "x = $100 as % of €50\n", "", true, "both values must be the same type"},

		// Error: Different quantity units
		{"kg vs meters", "x = 10 kg as % of 5 meters\n", "", true, "both values must be the same type"},

		// Division by zero
		{"div by zero", "x = $100 as % of $0\n", "", true, "division by zero"},

		// Currency synonym: $ and USD are the same currency
		{"$32 as % of 100 USD", "$32 as a % of 100 USD\n", "32%", false, ""},
		{"32 USD as % of $100", "32 USD as a % of $100\n", "32%", false, ""},

		// Currency synonym: EUR symbol vs code
		{"€50 as % of 200 EUR", "€50 as a % of 200 EUR\n", "25%", false, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nodes, err := parser.Parse(tt.input)
			if err != nil {
				t.Fatalf("parse error: %v", err)
			}
			interp := NewInterpreter()
			results, err := interp.Eval(nodes)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got results: %v", results)
				}
				if tt.errContains != "" && !strings.Contains(err.Error(), tt.errContains) {
					t.Errorf("error %q should contain %q", err.Error(), tt.errContains)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(results) != 1 {
				t.Fatalf("expected 1 result, got %d", len(results))
			}
			got := results[0].String()
			if got != tt.wantValue {
				t.Errorf("got %q, want %q", got, tt.wantValue)
			}
		})
	}
}

// TestFractionUnitConversion verifies that fractions with units can be
// converted using the "in" keyword (e.g., "1/2 hour in minutes").
func TestFractionUnitConversion(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantValue string
	}{
		{"1/2 hour in minutes", "x = 1/2 hour in minutes\n", "30 minutes"},
		{"1/4 cup in ml", "x = 1/4 cup in ml\n", "60 ml"},
		{"3/4 lb in oz", "x = 3/4 lb in oz\n", "12.000000000000002 oz"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nodes, err := parser.Parse(tt.input)
			if err != nil {
				t.Fatalf("parse error: %v", err)
			}
			interp := NewInterpreter()
			results, err := interp.Eval(nodes)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(results) != 1 {
				t.Fatalf("expected 1 result, got %d", len(results))
			}
			got := results[0].String()
			if got != tt.wantValue {
				t.Errorf("got %q, want %q", got, tt.wantValue)
			}
		})
	}
}

func qty(val int64, unit string) *types.Quantity {
	return &types.Quantity{Value: decimal.NewFromInt(val), Unit: unit}
}

// evalText parses and evaluates src, returning its last result.
func evalText(t *testing.T, src string) (types.Type, error) {
	t.Helper()
	nodes, err := parser.Parse(src)
	if err != nil {
		t.Fatalf("Parse(%q): %v", src, err)
	}
	results, err := NewInterpreter().Eval(nodes)
	if err != nil {
		return nil, err
	}
	return results[len(results)-1], nil
}

// requireExponentCeiling stops the test when powers are unbounded. The inputs
// that follow it would otherwise run for minutes and use all the memory.
func requireExponentCeiling(t *testing.T) {
	t.Helper()
	if _, err := evalText(t, "2 ^ 1001"); err == nil {
		t.Fatal("2 ^ 1001 has no error, so runaway powers are not tried")
	}
}

func TestExponentiationBounds(t *testing.T) {
	requireExponentCeiling(t)
	const ceiling = "exceeds maximum allowed magnitude (1000)"
	rejected := map[string]string{
		"2 ^ 1001":           "exponent 1001 " + ceiling,
		"2 ^ -1001":          "exponent -1001 " + ceiling,
		"2 ^ 1000.5":         "exponent 1000.5 " + ceiling,
		"2 ^ 300000":         "exponent 300000 " + ceiling,
		"1.01 ^ 500000":      "exponent 500000 " + ceiling,
		"(1/2) ^ 1001":       "exponent 1001 " + ceiling,
		"(1/2) ^ -1001":      "exponent -1001 " + ceiling,
		"2 ^ 1e99999999":     ceiling,
		"(1/2) ^ 1e99999999": ceiling,
		"(10 ^ 11) ^ 1000":   "larger than 10000 digits",
		"(10 ^ -11) ^ -1000": "larger than 10000 digits",
		"(10 ^ 100) ^ 999.5": "larger than 10000 digits",
		"1e99999999 ^ 2":     "larger than 10000 digits",
		"1e99999999 ^ 0.5":   "larger than 10000 digits",
	}
	for src, want := range rejected {
		t.Run(src, func(t *testing.T) {
			got, err := evalText(t, src)
			if err == nil {
				t.Fatalf("got %.40s, want an error", got)
			}
			if !strings.Contains(err.Error(), want) {
				t.Errorf("error = %q, want it to contain %q", err, want)
			}
		})
	}

	// Results that must stay exactly as they are.
	unchanged := map[string]string{
		"2 ^ 10":     "1024",
		"2 ^ 64":     "18446744073709551616",
		"1.05 ^ 30":  "4.321942375150662009157288198886473341473378241062164306640625",
		"2 ^ 0.5":    "1.4142136",
		"1.07 ^ 2.5": "1.184293768751272",
		"2 ^ -1000":  "0",
		"(2/3) ^ -2": "2 1/4",
		"0 ^ 5":      "0",
		"2 ^ 1000":   new(big.Int).Exp(big.NewInt(2), big.NewInt(1000), nil).String(),
	}
	for src, want := range unchanged {
		t.Run(src, func(t *testing.T) {
			got, err := evalText(t, src)
			if err != nil {
				t.Fatal(err)
			}
			if got.String() != want {
				t.Errorf("got %s, want %s", got, want)
			}
		})
	}
}

// Powers whose exact answer has an unbounded number of digits come back
// rounded, quickly, and right.
func TestExponentiationStaysSmall(t *testing.T) {
	requireExponentCeiling(t)
	cases := []struct{ src, wantPrefix string }{
		// Daily compounding over two years on a 16-digit rate.
		{"(1 + 0.05/365) ^ 730", "1.10516334912899622132305317154202639191527698544"},
		{"1.00000000000000000001 ^ 1000", "1.00000000000000001000000000000000004995"},
		{"(1.0001 ^ 1000) ^ 0.5", "1.05126846837676659"},
		{"1e-9000 ^ 0.5", "0"},
		{"1e8000 ^ 0.5", "1" + strings.Repeat("0", 4000)},
		{"1e-99999999 ^ 2", "0"},
		{"1e99999999 ^ -2", "0"},
		{"2 ^ 1e-99999999", "1"},
		{"(1/2) ^ 1e-99999999", "1"},
	}
	for _, c := range cases {
		t.Run(c.src, func(t *testing.T) {
			start := time.Now()
			got, err := evalText(t, c.src)
			if err != nil {
				t.Fatal(err)
			}
			if took := time.Since(start); took > 2*time.Second {
				t.Errorf("took %v", took)
			}
			text := got.String()
			if !strings.HasPrefix(text, c.wantPrefix) {
				t.Errorf("got %.80s, want it to start %.80s", text, c.wantPrefix)
			}
			if len(text) > 2*10_000+2 {
				t.Errorf("result has %d characters", len(text))
			}
		})
	}
}

// evalDecimal evaluates src and returns its value as a plain decimal.
func evalDecimal(t *testing.T, src string) decimal.Decimal {
	t.Helper()
	got, err := evalText(t, src)
	if err != nil {
		t.Fatalf("%s: %v", src, err)
	}
	number, ok := got.(*types.Number)
	if !ok {
		t.Fatalf("%s: got %T, want a number", src, got)
	}
	return number.Value
}

// 1e6 and 1000000 are the same number, so their fractional powers are equal
// to the last digit.
func TestFractionalPowersOfScientificNumbers(t *testing.T) {
	for zeros := 1; zeros <= 55; zeros++ {
		for _, power := range []string{"0.5", "0.25", "1.5", "-0.5", "0.3333"} {
			short := fmt.Sprintf("1e%d ^ %s", zeros, power)
			long := "1" + strings.Repeat("0", zeros) + " ^ " + power
			if got, want := evalDecimal(t, short), evalDecimal(t, long); !got.Equal(want) {
				t.Errorf("%s = %.40s, want %.40s as for the number written out", short, got, want)
			}
		}
	}

	// The written-out form could be wrong too, so squaring each root has to
	// give the number back.
	for zeros := 1; zeros <= 55; zeros++ {
		root := evalDecimal(t, fmt.Sprintf("1e%d ^ 0.5", zeros))
		number := decimal.New(1, int32(zeros))
		if off := root.Mul(root).Div(number).Sub(decOne).Abs(); off.GreaterThan(decimal.New(1, -6)) {
			t.Errorf("(1e%d ^ 0.5) squared is off by a factor of %s", zeros, off)
		}
	}

	same := map[string]string{
		"4e2 ^ 0.5":              "400 ^ 0.5",
		"1.5e6 ^ 0.5":            "1500000 ^ 0.5",
		"6.02e23 ^ 0.5":          "602000000000000000000000 ^ 0.5",
		"(1e3 * 1e3) ^ 0.5":      "1000000 ^ 0.5",
		"x = 1e6\nx ^ 0.5":       "1000000 ^ 0.5",
		"compound(1e6, 5%, 2.5)": "compound(1000000, 5%, 2.5)",
	}
	for short, long := range same {
		if got, want := evalDecimal(t, short), evalDecimal(t, long); !got.Equal(want) {
			t.Errorf("%q = %s, want %s", short, got, want)
		}
	}
}
