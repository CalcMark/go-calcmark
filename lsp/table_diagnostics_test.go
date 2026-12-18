package lsp

import (
	"strings"
	"testing"
)

// WP-A1.4: a line that reads a named table's column evaluates, so it
// must not also carry an "undefined variable" error for the table.
func TestNamedTableReferenceHasNoFalseUndefinedError(t *testing.T) {
	table := "<!-- table: rates (role, rate, hc) -->\n| Role | Rate | HC |\n|------|------|----|\n| Senior | $250 | 2 |\n| Junior | $150 | 5 |\n"
	cases := map[string]struct {
		source  string
		editing int
	}{
		"blank line between":           {table + "\ncost = rates.rate * rates.hc\ntotal = sum(cost)\n", -1},
		"caret on the calc line":       {table + "\ncost = rates.rate * rates.hc\ntotal = sum(cost)\n", 6},
		"calc right under the table":   {table + "cost = rates.rate * rates.hc\n", -1},
		"in a cm fence":                {table + "\n```cm\ncost = rates.rate * 2\n```\n", -1},
		"heading between":              {table + "\n## Costs\n\ncost = sum(rates.rate)\n", -1},
		"bare column use in aggregate": {table + "\navg_rate = avg(rates.rate)\n", -1},
	}
	s := NewServer()
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			snap := s.evaluateEditing(tc.source, tc.editing)
			for _, d := range snap.Diagnostics {
				if strings.Contains(d.Message, "undefined variable") {
					t.Errorf("line %d: %s", d.DocLine, d.Message)
				}
			}
		})
	}
}
