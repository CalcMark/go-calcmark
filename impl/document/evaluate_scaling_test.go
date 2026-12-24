package document

import (
	"fmt"
	"strings"
	"testing"

	"github.com/CalcMark/go-calcmark/v2/spec/document"
)

// allocsToEvaluate counts the allocations of evaluating a document made of
// that many sections, each with some prose and a calculation block.
func allocsToEvaluate(t *testing.T, sections int) float64 {
	t.Helper()
	var b strings.Builder
	for i := range sections {
		fmt.Fprintf(&b, "Section %d notes.\n\nprice_%d = $%d\ntax_%d = price_%d * 8%%\ntotal_%d = price_%d + tax_%d\n\n", i, i, 100+i, i, i, i, i, i)
	}
	doc, err := document.NewDocument(b.String())
	if err != nil {
		t.Fatal(err)
	}
	return testing.AllocsPerRun(1, func() {
		if err := NewEvaluator().Evaluate(doc); err != nil {
			t.Fatal(err)
		}
	})
}

// Four times the document should take about four times the work. Copying every
// variable defined so far into each block made it grow with the square instead.
func TestEvaluateWorkGrowsWithTheDocument(t *testing.T) {
	small, large := allocsToEvaluate(t, 100), allocsToEvaluate(t, 400)
	if ratio := large / small; ratio > 4.5 {
		t.Errorf("4x the sections took %.1fx the allocations (%.0f, then %.0f)", ratio, small, large)
	}
}
