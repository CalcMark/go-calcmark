package interpreter_test

import (
	"testing"

	"github.com/CalcMark/go-calcmark/v2/impl/interpreter"
	"github.com/CalcMark/go-calcmark/v2/spec/parser"
)

// evalLast parses and evaluates src and returns the display string of the
// last result. It fails the test on any parse or eval error.
func evalLast(t *testing.T, src string) string {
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
	return results[len(results)-1].String()
}

// Amount of substance (the mole) is an SI base quantity. A chemistry
// student expects mol, mmol and friends to convert like any other unit.
func TestAmountOfSubstanceUnits(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"mol literal", "2 mol\n", "2 mol"},
		{"mole word", "2 moles\n", "2 moles"},
		{"mmol to mol", "250 mmol as mol\n", "0.25 mol"},
		{"mol to mmol", "2 mol as mmol\n", "2000 mmol"},
		{"umol to mmol", "1500 umol as mmol\n", "1.5 mmol"},
		{"micro sign", "1500 µmol as mmol\n", "1.5 mmol"},
		{"nmol to umol", "500 nmol as umol\n", "0.5 umol"},
		{"kmol to mol", "1.5 kmol in mol\n", "1500 mol"},
		{"moles word to mmol", "3 moles in millimoles\n", "3000 millimoles"},
		{"mixed addition", "1 mol + 500 mmol\n", "1.5 mol"},
		{"scalar multiply", "0.5 mol * 3\n", "1.5 mol"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := evalLast(t, tt.input); got != tt.want {
				t.Errorf("%q = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

// Moles measure a count of particles, not mass or volume, so mixing them
// must stay an error rather than silently converting.
func TestAmountOfSubstanceIncompatible(t *testing.T) {
	for _, src := range []string{"2 mol as g\n", "2 mol + 3 g\n"} {
		nodes, err := parser.Parse(src)
		if err != nil {
			continue // a parse error also rejects it
		}
		if _, err := interpreter.NewInterpreter().Eval(nodes); err == nil {
			t.Errorf("%q: expected an error, got none", src)
		}
	}
}
