package parser

import (
	"testing"

	"github.com/CalcMark/go-calcmark/v2/spec/ast"
)

// "~value" parses to the same NapkinConversion as "value as napkin".
func TestTildeParsesAsNapkin(t *testing.T) {
	cases := []struct{ input, want string }{
		{"x = ~47\n", "x = 47 as napkin\n"},
		{"x = ~-47\n", "x = -47 as napkin\n"},
		{"x = ~$1200\n", "x = $1200 as napkin\n"},
		{"x = ~100 MB\n", "x = 100 MB as napkin\n"},
		{"x = ~y\n", "x = y as napkin\n"},
		{"x = ~(1 + 2)\n", "x = (1 + 2) as napkin\n"},
		{"x = ~2^10\n", "x = (2^10) as napkin\n"},
		{"x = ~1000 * 3\n", "x = (1000 as napkin) * 3\n"},
		{"x = 3 * ~1000\n", "x = 3 * (1000 as napkin)\n"},
	}
	for _, c := range cases {
		t.Run(c.input, func(t *testing.T) {
			got, err := Parse(c.input)
			if err != nil {
				t.Fatalf("Parse(%q): %v", c.input, err)
			}
			want, err := Parse(c.want)
			if err != nil {
				t.Fatalf("Parse(%q): %v", c.want, err)
			}
			if len(got) != 1 || len(want) != 1 {
				t.Fatalf("Parse(%q) = %d nodes, Parse(%q) = %d nodes, want 1 each", c.input, len(got), c.want, len(want))
			}
			if got[0].String() != want[0].String() {
				t.Errorf("Parse(%q) = %s, want %s", c.input, got[0], want[0])
			}
			assign, ok := got[0].(*ast.Assignment)
			if !ok {
				t.Fatalf("Parse(%q) = %T, want an assignment", c.input, got[0])
			}
			if r := assign.Value.GetRange(); r == nil {
				t.Errorf("Parse(%q) value has no range", c.input)
			}
		})
	}
}

// "~" must touch the value it estimates, can't stand alone, and "~~"
// is markdown strikethrough, never a double estimate.
func TestTildeRejectsLooseForms(t *testing.T) {
	for _, input := range []string{
		"x = ~ 47\n",
		"x = 47~\n",
		"x = ~\n",
		"x = ~~47\n",
		"~~47~~\n",
		"x = 5 ~ 3\n",
	} {
		t.Run(input, func(t *testing.T) {
			if nodes, err := Parse(input); err == nil && len(nodes) > 0 {
				t.Errorf("Parse(%q) = %v, want an error", input, nodes)
			}
		})
	}
}
