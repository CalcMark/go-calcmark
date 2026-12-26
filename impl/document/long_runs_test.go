package document

import (
	"fmt"
	"strings"
	"testing"

	"github.com/CalcMark/go-calcmark/v2/spec/document"
)

// The token limit is for one line, so any number of calculations can follow
// each other without a blank line (go-calcmark#285).
func TestLongRunsOfCalculationsHaveResults(t *testing.T) {
	const lines = 5000
	var src strings.Builder
	for i := range lines {
		fmt.Fprintf(&src, "v%d = %d + 1\n", i, i)
	}
	results := evaluateSingleBlock(t, src.String()).Results()
	if len(results) != lines {
		t.Fatalf("%d results, want %d", len(results), lines)
	}
	for i, r := range results {
		if want := fmt.Sprint(i + 1); r == nil || r.String() != want {
			t.Fatalf("line %d = %v, want %s", i+1, r, want)
		}
	}
}

// A line past the limit isn't calculated, and the lines around it are.
func TestALineWithTooManyTokensIsTheOnlyOneWithoutAResult(t *testing.T) {
	long := "x = 1" + strings.Repeat(" + 1", 6000)
	for name, src := range map[string]string{
		"on its own":    "a = 1\n" + long + "\ny = 2\n",
		"in a cm fence": "```cm\na = 1\n" + long + "\ny = 2\n```\n",
	} {
		t.Run(name, func(t *testing.T) {
			var got []string
			warned := false
			for _, node := range evaluated(t, src).GetBlocks() {
				switch b := node.Block.(type) {
				case *document.CalcBlock:
					warned = warned || len(b.Diagnostics()) > 0
					for _, r := range b.Results() {
						if r != nil {
							got = append(got, r.String())
						}
					}
				case *document.TextBlock:
					warned = warned || len(b.Diagnostics()) > 0
				}
			}
			if strings.Join(got, " ") != "1 2" {
				t.Errorf("results = %.80v, want 1 and 2", got)
			}
			if !warned {
				t.Error("nothing says the long line isn't calculated")
			}
		})
	}
}
