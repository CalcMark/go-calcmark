package document

import (
	"slices"
	"testing"
)

// When a defined name is used where a unit symbol could go ("20 / s",
// "3x"), the interpreter reads the variable. Editing that variable must
// therefore recompute the line that uses it.
func TestUnitSymbolNamingAVariableIsADependency(t *testing.T) {
	cases := []struct{ name, user string }{
		{"slash rate denominator", "y = 20 / s"},
		{"tight slash", "y = 20/s"},
		{"number then name", "y = 3s"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			doc, err := NewDocument("s = 10\n\n# heading\n\n" + c.user + "\n")
			if err != nil {
				t.Fatalf("NewDocument: %v", err)
			}
			blocks := doc.GetBlocks()
			defID, userID := blocks[0].ID, blocks[len(blocks)-1].ID
			result, err := doc.ReplaceBlockSource(defID, []string{"s = 4"})
			if err != nil {
				t.Fatalf("ReplaceBlockSource: %v", err)
			}
			if !slices.Contains(result.AffectedBlockIDs, userID) {
				t.Errorf("editing s should affect %q; affected = %v", c.user, result.AffectedBlockIDs)
			}
		})
	}
}

// Unit symbols are not variable references for anything that lists what a
// line reads (the TUI footer, hover): "100 MB/s" reads nothing.
func TestUnitSymbolsAreNotStatementReferences(t *testing.T) {
	for _, src := range []string{"100 MB/s\n", "y = 3s\n", "5 GB per day\n"} {
		doc, err := NewDocument(src)
		if err != nil {
			t.Fatalf("NewDocument: %v", err)
		}
		cb := doc.GetBlocks()[0].Block.(*CalcBlock)
		if len(cb.Dependencies()) != 0 {
			t.Errorf("%q: Dependencies() = %v, want none", src, cb.Dependencies())
		}
	}
}
