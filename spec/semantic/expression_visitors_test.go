package semantic_test

import (
	"testing"

	"github.com/CalcMark/go-calcmark/v2/spec/parser"
	"github.com/CalcMark/go-calcmark/v2/spec/semantic"
)

// checkSource parses src and returns the checker's diagnostics, so the nodes
// checked are the ones the parser really builds.
func checkSource(t *testing.T, src string) []semantic.Diagnostic {
	t.Helper()
	nodes, err := parser.Parse(src)
	if err != nil {
		t.Fatalf("Parse(%q): %v", src, err)
	}
	return semantic.NewChecker().Check(nodes)
}

func undefinedCount(diags []semantic.Diagnostic) int {
	n := 0
	for _, d := range diags {
		if d.Code == semantic.DiagUndefinedVariable {
			n++
		}
	}
	return n
}

func TestCheckerPreciseConversion(t *testing.T) {
	if diags := checkSource(t, "undefined_var as precise\n"); undefinedCount(diags) != 1 {
		t.Errorf("undefined_var as precise: got %v, want one %s", diags, semantic.DiagUndefinedVariable)
	}
	if diags := checkSource(t, "x = 1/3\nx as precise\n"); len(diags) != 0 {
		t.Errorf("x as precise: got %v, want no diagnostics", diags)
	}
}

// Every expression that wraps another reports the undefined names inside it.
func TestCheckerVisitsWrappedExpressions(t *testing.T) {
	cases := []struct {
		name, src string
		undefined int
	}{
		{"comparison", "missing_a > missing_b\n", 2},
		{"unary", "-missing_a\n", 1},
		{"unit conversion", "missing_a in kg\n", 1},
		{"napkin conversion", "missing_a as napkin\n", 1},
		{"percentage of", "10% of missing_a\n", 1},
		{"as percent of", "missing_a as % of missing_b\n", 2},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if diags := checkSource(t, c.src); undefinedCount(diags) != c.undefined {
				t.Errorf("got %v, want %d %s", diags, c.undefined, semantic.DiagUndefinedVariable)
			}
		})
	}
}

func TestCheckerCapacityWarnsOnMixedDataSizeBases(t *testing.T) {
	mixed := checkSource(t, "10 TB at 2 TiB per disk\n")
	if len(mixed) != 1 || mixed[0].Code != semantic.DiagMixedBaseUnits {
		t.Errorf("mixed bases: got %v, want one %s", mixed, semantic.DiagMixedBaseUnits)
	}
	if same := checkSource(t, "10 TB at 2 TB per disk\n"); len(same) != 0 {
		t.Errorf("same base: got %v, want no diagnostics", same)
	}
}
