package interpreter_test

import (
	"math"
	"strings"
	"testing"

	"github.com/CalcMark/go-calcmark/v2/impl/interpreter"
	"github.com/CalcMark/go-calcmark/v2/spec/parser"
	"github.com/CalcMark/go-calcmark/v2/spec/types"
)

// TestUnitEdgeCases tests edge cases for new unit categories
func TestUnitEdgeCases(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		// Zero values should work
		{"zero celsius", "0 celsius", false},
		{"zero fahrenheit", "0 fahrenheit", false},
		{"zero kelvin", "0 kelvin", false},
		{"zero watts", "0 watts", false},
		{"zero joules", "0 joules", false},
		{"zero mps", "0 mps", false},

		// Very large numbers
		{"million watts", "1000000 watts in megawatts", false},
		{"thousand hp", "1000 horsepower in kilowatts", false},

		// Very small numbers
		{"milliwatt equivalent", "0.001 kilowatts in watts", false},
		{"small calories", "0.1 calories in joules", false},

		// Chained conversions (should work - convert final result)
		{"chained temp", "100 celsius in fahrenheit", false},

		// Invalid: mixing incompatible units
		{"temp + length", "10 celsius + 5 meters", true},
		{"speed + energy", "50 mph + 100 joules", true},
		{"power + mass", "100 watts + 10 kg", true},

		// Invalid: converting incompatible units
		{"temp to length", "100 celsius in meters", true},
		{"speed to power", "50 mph in watts", true},
		{"energy to mass", "1000 joules in kilograms", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nodes, err := parser.Parse(tt.input + "\n")
			if err != nil {
				if !tt.wantErr {
					t.Fatalf("Parse error: %v", err)
				}
				return
			}

			interp := interpreter.NewInterpreter()
			_, err = interp.Eval(nodes)

			if tt.wantErr && err == nil {
				t.Errorf("Expected error but got none for: %s", tt.input)
			} else if !tt.wantErr && err != nil {
				t.Errorf("Unexpected error for %s: %v", tt.input, err)
			}
		})
	}
}

// TestUnitAliasConsistency verifies that all aliases produce identical numeric values
func TestUnitAliasConsistency(t *testing.T) {
	tests := []struct {
		name    string
		aliases []string // Different ways to write the same thing
	}{
		{
			"celsius aliases",
			[]string{"100 celsius", "100 c", "100 degc"},
		},
		{
			"fahrenheit aliases",
			[]string{"212 fahrenheit", "212 f", "212 degf"},
		},
		{
			"kelvin aliases",
			[]string{"373 kelvin", "373 k"},
		},
		{
			"watts aliases",
			[]string{"1000 watts", "1000 w", "1000 watt"},
		},
		{
			"kilowatts aliases",
			[]string{"1 kilowatts", "1 kw", "1 kilowatt"},
		},
		{
			"horsepower aliases",
			[]string{"5 horsepower", "5 hp"},
		},
		{
			"joules aliases",
			[]string{"1000 joules", "1000 j", "1000 joule"},
		},
		{
			"calories aliases",
			[]string{"100 calories", "100 cal", "100 calorie"},
		},
		{
			"speed aliases (no slash)",
			[]string{"60 mps"},
		},
		{
			"kph aliases",
			[]string{"100 kph", "100 kmh"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var quantities []*types.Quantity

			for _, alias := range tt.aliases {
				nodes, err := parser.Parse(alias + "\n")
				if err != nil {
					t.Fatalf("Parse error for %s: %v", alias, err)
				}

				interp := interpreter.NewInterpreter()
				res, err := interp.Eval(nodes)
				if err != nil {
					t.Fatalf("Eval error for %s: %v", alias, err)
				}

				if len(res) == 0 {
					t.Fatalf("No results for %s", alias)
				}

				q, ok := res[0].(*types.Quantity)
				if !ok {
					t.Fatalf("Expected *types.Quantity for %s, got %T (%v)", alias, res[0], res[0])
				}
				quantities = append(quantities, q)
			}

			first := quantities[0]
			for i, q := range quantities[1:] {
				if !q.Value.Equal(first.Value) {
					t.Errorf("Alias %s produced value %s, want %s", tt.aliases[i+1], q.Value, first.Value)
				}
			}
		})
	}
}

// TestUnitPrecision verifies converted Quantity values and units within tolerance
func TestUnitPrecision(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		wantVal  float64
		tol      float64
		wantUnit string
	}{
		{
			name:     "celsius to fahrenheit precision",
			input:    "100 celsius in fahrenheit",
			wantVal:  212.0,
			tol:      0.01,
			wantUnit: "fahrenheit",
		},
		{
			name:     "hp to watts precision",
			input:    "1 horsepower in watts",
			wantVal:  745.7,
			tol:      0.1,
			wantUnit: "watts",
		},
		{
			name:     "kph to mph precision",
			input:    "100 kph in mph",
			wantVal:  62.1371,
			tol:      0.01,
			wantUnit: "mph",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nodes, err := parser.Parse(tt.input + "\n")
			if err != nil {
				t.Fatalf("Parse error: %v", err)
			}

			interp := interpreter.NewInterpreter()
			results, err := interp.Eval(nodes)
			if err != nil {
				t.Fatalf("Eval error: %v", err)
			}

			if len(results) == 0 {
				t.Fatal("No results")
			}

			q, ok := results[0].(*types.Quantity)
			if !ok {
				t.Fatalf("Expected *types.Quantity for %s, got %T (%v)", tt.input, results[0], results[0])
			}
			gotVal := q.Value.InexactFloat64()
			if math.Abs(gotVal-tt.wantVal) > tt.tol {
				t.Errorf("%s: value = %v, want %v ± %v", tt.input, gotVal, tt.wantVal, tt.tol)
			}
			if q.Unit != tt.wantUnit {
				t.Errorf("%s: unit = %q, want %q", tt.input, q.Unit, tt.wantUnit)
			}
		})
	}
}

func TestModuloByZero(t *testing.T) {
	nodes, err := parser.Parse("10 % 0\n")
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}
	interp := interpreter.NewInterpreter()
	_, err = interp.Eval(nodes)
	if err == nil {
		t.Fatal("expected error for 10 % 0, got nil")
	}
	if !strings.Contains(strings.ToLower(err.Error()), "modulo") && !strings.Contains(strings.ToLower(err.Error()), "zero") {
		t.Errorf("expected modulo/zero error message, got: %v", err)
	}
}

func TestFractionNapkinRounding(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"1/7 rounds to 1/8", "1/7 as napkin", "~1/8"},
		{"exact 1/3 stays 1/3", "1/3 as napkin", "~1/3"},
		{"5/11 rounds to 1/2", "5/11 as napkin", "~1/2"},
		{"negative -1/7 rounds to -1/8", "-1/7 as napkin", "~-1/8"},
		{"mixed fraction 19/8 rounds cleanly", "19/8 as napkin", "~2 3/8"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nodes, err := parser.Parse(tt.input + "\n")
			if err != nil {
				t.Fatalf("Parse(%q) error: %v", tt.input, err)
			}
			interp := interpreter.NewInterpreter()
			results, err := interp.Eval(nodes)
			if err != nil {
				t.Fatalf("Eval(%q) error: %v", tt.input, err)
			}
			if len(results) != 1 {
				t.Fatalf("expected 1 result, got %d", len(results))
			}
			f, ok := results[0].(*types.Fraction)
			if !ok {
				t.Fatalf("expected *types.Fraction, got %T (%v)", results[0], results[0])
			}
			if !f.IsNapkin {
				t.Errorf("expected IsNapkin=true for %q", tt.input)
			}
			if got := f.String(); got != tt.want {
				t.Errorf("Eval(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestNegativeFractionExponent(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"(1/2)^-2 equals 4", "(1/2)^-2", "4"},
		{"(2/3)^-1 equals 3/2", "(2/3)^-1", "1 1/2"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nodes, err := parser.Parse(tt.input + "\n")
			if err != nil {
				t.Fatalf("Parse(%q) error: %v", tt.input, err)
			}
			interp := interpreter.NewInterpreter()
			results, err := interp.Eval(nodes)
			if err != nil {
				t.Fatalf("Eval(%q) error: %v", tt.input, err)
			}
			if len(results) != 1 {
				t.Fatalf("expected 1 result, got %d", len(results))
			}
			if got := results[0].String(); got != tt.want {
				t.Errorf("Eval(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
