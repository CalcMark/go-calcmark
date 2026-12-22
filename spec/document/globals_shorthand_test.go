package document

import "testing"

const shorthandGlobals = "---\ncalcmark:\n  scale: 2\n  globals:\n    tax_rate: 8%\n    dist: 5 km\n---\n"

// lineIsCalc reports whether line, alone in a document after frontmatter,
// is a calculation. The caret is on the line when editing.
func lineIsCalc(t *testing.T, frontmatter, line string, editing bool) bool {
	t.Helper()
	caret := -1
	if editing {
		caret = countLines(frontmatter)
	}
	doc, err := NewDocumentEditing(frontmatter+line+"\n", caret)
	if err != nil {
		t.Fatal(err)
	}
	blocks := doc.GetBlocks()
	if len(blocks) != 1 {
		t.Fatalf("%q: got %d blocks, want 1", line, len(blocks))
	}
	return blocks[0].Block.Type() == BlockCalculation
}

func countLines(s string) int {
	n := 0
	for _, r := range s {
		if r == '\n' {
			n++
		}
	}
	return n
}

// A line that starts with `@name` is a calculation only when the name is a
// global (or scale) and the whole line calculates (go-calcmark#250 S3).
func TestLineStartingWithAtName(t *testing.T) {
	tests := []struct {
		line                 string
		withGlobals, without bool
	}{
		{"@tax_rate", true, false},
		{"@tax_rate * 100", true, false},
		{"@dist in m", true, false},
		{"~@tax_rate", true, false},
		{"-@tax_rate", true, true}, // starts with "-", as today
		{"@scale * 3", true, true},
		{"@globals.tax_rate", true, true},
		{"@globals.nope", true, true},
		{"x = @tax_rate", true, true},
		{"x = @nope", true, true},
		{"@tax_rate = 5", true, false},

		{"@sam", false, false},
		{"@sam thanks", false, false},
		{"@sam thanks for the help", false, false},
		{"@sam, thanks", false, false},
		{"@sam/repo", false, false},
		{"@media print", false, false},
		{"@types/node", false, false},
		{"@convert_to", false, false},
		{"@Tax_Rate * 100", false, false},
		{"@tax_rate is what we pay", false, false},
		{"@tax_rate, @sam", false, false},
	}
	for _, tt := range tests {
		t.Run(tt.line, func(t *testing.T) {
			if got := lineIsCalc(t, shorthandGlobals, tt.line, false); got != tt.withGlobals {
				t.Errorf("with globals: calculation = %v, want %v", got, tt.withGlobals)
			}
			if got := lineIsCalc(t, "", tt.line, false); got != tt.without {
				t.Errorf("without globals: calculation = %v, want %v", got, tt.without)
			}
		})
	}
}

// An unfinished line stays a calculation while the caret is on it, so it
// does not flip on every keystroke. Prose does not.
func TestUnfinishedShorthandLineUnderTheCaret(t *testing.T) {
	tests := []struct {
		line string
		want bool
	}{
		{"@tax_rate *", true},
		{"@tax_rate * (1 +", true},
		{"@tax_rate is what we pay", false},
		{"@sam *", false},
	}
	for _, tt := range tests {
		t.Run(tt.line, func(t *testing.T) {
			if got := lineIsCalc(t, shorthandGlobals, tt.line, true); got != tt.want {
				t.Errorf("calculation = %v, want %v", got, tt.want)
			}
		})
	}
}

// "@" elsewhere in a line means what it always has (go-calcmark#250 S6).
func TestAtInOtherTextIsUntouched(t *testing.T) {
	for _, line := range []string{
		"sam@example.com", "x = sam@example.com", "thanks @tax_rate", "3 @ 2",
		"3 apples @ $2", "- @tax_rate", "`@tax_rate`", "price@tax_rate",
		"@ 5", "@5", "@.tax_rate", "@tax_rate.foo", "> @tax_rate", "x = 5 @tax_rate",
	} {
		t.Run(line, func(t *testing.T) {
			if lineIsCalc(t, shorthandGlobals, line, false) {
				t.Error("read as a calculation, want text")
			}
		})
	}
}

// Changing only the frontmatter changes how the line reads.
func TestAddingAGlobalMakesTheLineACalculation(t *testing.T) {
	const line = "@rate * 2"
	if lineIsCalc(t, "---\ncalcmark:\n  globals:\n    other: 1\n---\n", line, false) {
		t.Error("@rate is not a global yet, want text")
	}
	if !lineIsCalc(t, "---\ncalcmark:\n  globals:\n    rate: 1\n---\n", line, false) {
		t.Error("@rate is a global, want a calculation")
	}
}
