package interpreter_test

import (
	"testing"

	"github.com/CalcMark/go-calcmark/v2/format/display"
	"github.com/CalcMark/go-calcmark/v2/impl/interpreter"
	"github.com/CalcMark/go-calcmark/v2/spec/parser"
)

// A ratio is an amount per one of any unit, not only per unit of time:
// grams per mole, moles per litre, dollars per kilogram, people per table.
// Time rates (MB/s, $/hour) keep their own tests; these pin the general case.
func TestRatioUnits(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		// Writing a ratio
		{"slash literal", "18 g/mol\n", "18 g/mol"},
		{"per literal", "18 g per mol\n", "18 g/mol"},
		{"keeps unit case", "0.5 mol/L\n", "0.5 mol/L"},
		{"currency per mass", "4 dollars/kg\n", "4 dollars/kg"},
		{"custom denominator via per", "8 people per table\n", "8 people/table"},

		// ratio × its denominator → numerator
		{"times denominator", "18 g/mol * 2 mol\n", "36 g"},
		{"denominator times ratio", "2 mol * 18 g/mol\n", "36 g"},
		{"denominator converts", "18 g/mol * 500 mmol\n", "9 g"},
		{"via variable", "molar_mass = 18 g/mol\nmolar_mass * 2 mol\n", "36 g"},
		{"custom units cancel", "seats = 8 people per table\nseats * 5 table\n", "40 people"},
		{"fuel economy", "15 km/L * 40 L\n", "600 km"},

		// numerator ÷ ratio → denominator
		{"numerator over ratio", "36 g / 18 g/mol\n", "2 mol"},
		{"numerator converts", "500 mg / 20 g/mol\n", "0.025 mol"},
		{"distance over economy", "600 km / 15 km/L\n", "40 l"},  // display writes litres as l
		{"moles over molarity", "0.5 mol / 2 mol/L\n", "250 ml"}, // display picks the readable scale

		// quantity ÷ different quantity → ratio
		{"quantity over quantity", "0.5 mol / 0.25 L\n", "2 mol/L"},
		{"mass over volume", "10 g / 2 mL\n", "5 g/mL"},
		{"variables divide", "n = 0.5 mol\nv = 0.25 L\nn / v\n", "2 mol/L"},
		{"molarity round trip", "c = 0.5 mol / 0.25 L\nc * 0.1 L\n", "0.2 mol"},

		// Same-kind division still gives a plain number
		{"same category ratio", "36 g / 18 g\n", "2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := evalShown(t, tt.input); got != tt.want {
				t.Errorf("%q = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

// Converting a ratio rescales its numerator, its denominator, or both.
// Compared raw, since display re-picks a readable scale on its own.
func TestRatioUnitConversion(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"convert both sides", "2 mol/L in mmol/mL\n", "2 mmol/mL"},
		{"convert denominator", "18 g/mol in g/mmol\n", "0.018 g/mmol"},
		{"denominator to smaller unit", "2 mol/L in mol/mL\n", "0.002 mol/mL"},
		{"per spelling", "2 mol/L in mmol per mL\n", "2 mmol/mL"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := evalLast(t, tt.input); got != tt.want {
				t.Errorf("%q = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

// A ratio only cancels against its own denominator's kind. Multiplying
// grams-per-mole by litres has no meaning and must stay an error.
func TestRatioUnitsRefuseMismatches(t *testing.T) {
	for _, src := range []string{
		"18 g/mol * 2 L\n",
		"2 L / 18 g/mol\n",
	} {
		t.Run(src, func(t *testing.T) {
			nodes, err := parser.Parse(src)
			if err != nil {
				return // a parse error also rejects it
			}
			if got, err := interpreter.NewInterpreter().Eval(nodes); err == nil {
				t.Errorf("%q: expected an error, got %v", src, got)
			}
		})
	}
}

// A name the reader defined still beats a unit symbol after a slash, as it
// already does for time units: with `L = 4`, `20 g/L` divides by 4.
func TestRatioUnitsVariableShadowsUnit(t *testing.T) {
	if got := evalLast(t, "L = 4\n20 g/L\n"); got != "5 g" {
		t.Errorf("got %q, want %q", got, "5 g")
	}
}

// evalShown evaluates src and returns its last result as the reader sees it,
// which rounds away float noise from unit conversion (0.018000000000000002).
func evalShown(t *testing.T, src string) string {
	t.Helper()
	nodes, err := parser.Parse(src)
	if err != nil {
		t.Fatalf("parse %q: %v", src, err)
	}
	results, err := interpreter.NewInterpreter().Eval(nodes)
	if err != nil {
		t.Fatalf("eval %q: %v", src, err)
	}
	if len(results) == 0 {
		t.Fatalf("eval %q: no results", src)
	}
	return display.Format(results[len(results)-1])
}

// AVOGADRO is the number of particles in one mole, exact since the 2019 SI
// redefinition. As a count per mole it turns moles into a particle count.
func TestAvogadroConstant(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"value", "AVOGADRO\n", "602214076000000000000000 /mol"},
		{"moles to particles", "2 mol * AVOGADRO\n", "1204428152000000000000000"},
		{"millimoles convert", "AVOGADRO * 1 mmol\n", "602214076000000000000"},
		{"particles to moles", "1204428152000000000000000 / AVOGADRO\n", "2 mol"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := evalLast(t, tt.input); got != tt.want {
				t.Errorf("%q = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
