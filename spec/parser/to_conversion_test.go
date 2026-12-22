package parser

import (
	"testing"

	"github.com/CalcMark/go-calcmark/v2/spec/ast"
)

// "to" builds the same conversion as "in" (go-calcmark#243 C4).
func TestToParsesLikeIn(t *testing.T) {
	for _, pair := range [][2]string{
		{"32 USD to GBP\n", "32 USD in GBP\n"},
		{"32 usd to gbp\n", "32 usd in gbp\n"},
		{"10 km to m\n", "10 km in m\n"},
		{"1 day to s\n", "1 day in s\n"},
		{"10 km to nautical miles\n", "10 km in nautical miles\n"},
		{"10 km/hour to m/s\n", "10 km/hour in m/s\n"},
		{"10 m/s to inch per second\n", "10 m/s in inch per second\n"},
		{"3 kg to pound-force\n", "3 kg in pound-force\n"},
	} {
		to, err := Parse(pair[0])
		if err != nil {
			t.Errorf("%q: %v", pair[0], err)
			continue
		}
		in, err := Parse(pair[1])
		if err != nil {
			t.Fatalf("%q: %v", pair[1], err)
		}
		a, okA := to[0].(*ast.UnitConversion)
		b, okB := in[0].(*ast.UnitConversion)
		if !okA || !okB {
			t.Errorf("%q parsed as %T, %q as %T; want conversions", pair[0], to[0], pair[1], in[0])
			continue
		}
		if a.TargetUnit != b.TargetUnit || a.TargetTimeUnit != b.TargetTimeUnit {
			t.Errorf("%q converts to %s/%s, %q to %s/%s", pair[0], a.TargetUnit, a.TargetTimeUnit, pair[1], b.TargetUnit, b.TargetTimeUnit)
		}
	}
}

// The end of "from A to B" is not a conversion.
func TestToStillEndsAPeriod(t *testing.T) {
	nodes, err := Parse("from Apr 1 2026 to Jul 4 2026\n")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := nodes[0].(*ast.UnitConversion); ok {
		t.Errorf("parsed as a conversion: %v", nodes[0])
	}
}
