package document

import "testing"

// Mirror of detector_prose_typing_test.go for the opposite direction:
// a user editing an existing assignment must never see the line flip
// from calc to text just because an intermediate keystroke leaves it
// unbalanced.
//
// Motivating edit: turn `time = distance / speed` into
// `time = number(distance) / number(speed)` by typing `number(` and `)`
// around the existing names. States such as
// `time = number(distance / speed` fail the strict parser at end of
// line. Before this rule the detector demoted them to text, split the
// calc block in two, and the editor re-spaced and re-styled the line on
// almost every keystroke.
//
// The rule: while the caret is on it (the editing line), an `IDENT =`
// line whose parse error sits at end of line is a viable prefix of a
// calculation, so it stays calc. Once the caret leaves, a line that still
// does not parse is text again (Dylan, 2026-12-12: "at that point it's
// just text"). Prose shaped like an assignment (`x = the thing we want`)
// fails mid-line and stays text even while being edited.

const calcTypingPreamble = "distance = 100 km\nspeed = 5 miles\n"

// wrapEditStates returns every intermediate line produced by typing
// `number(` before `distance`, `)` after it, `number(` before `speed`
// and `)` at the end, one character at a time.
func wrapEditStates() []string {
	type insertion struct {
		at   string // insert immediately before this substring's first occurrence ("" = end of line)
		text string
	}
	line := "time = distance / speed"
	steps := []insertion{
		{at: "distance", text: "number("},
		{at: " / ", text: ")"},
		{at: "speed", text: "number("},
		{at: "", text: ")"},
	}
	states := []string{line}
	for _, step := range steps {
		for i := 1; i <= len(step.text); i++ {
			partial := step.text[:i]
			pos := len(line)
			if step.at != "" {
				pos = indexOf(line, step.at)
			}
			states = append(states, line[:pos]+partial+line[pos:])
		}
		pos := len(line)
		if step.at != "" {
			pos = indexOf(line, step.at)
		}
		line = line[:pos] + step.text + line[pos:]
	}
	return states
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return len(s)
}

func TestWrapEditStatesEndAtTargetLine(t *testing.T) {
	states := wrapEditStates()
	if got, want := states[len(states)-1], "time = number(distance) / number(speed)"; got != want {
		t.Fatalf("last state = %q, want %q", got, want)
	}
}

// Every intermediate state keeps the three lines in one calc block while
// the caret is on line 3 (0-based line 2).
func TestEditingAssignmentNeverFlipsBlockKind(t *testing.T) {
	d := NewDetector().WithEditingLine(2)
	for _, state := range wrapEditStates() {
		t.Run(state, func(t *testing.T) {
			blocks, err := d.DetectBlocks(calcTypingPreamble + state)
			if err != nil {
				t.Fatalf("DetectBlocks error = %v", err)
			}
			if len(blocks) != 1 {
				t.Fatalf("expected 1 block, got %d", len(blocks))
			}
			if got := blocks[0].Type(); got != BlockCalculation {
				t.Errorf("block type = %v, want BlockCalculation", got)
			}
		})
	}
}

// Half-typed assignments at end of line stay calc while being edited.
func TestHalfTypedAssignmentIsCalculationWhileEditing(t *testing.T) {
	for _, line := range []string{
		"time =",
		"time = number(",
		"time = number(distance",
		"time = distance /",
		"total = 5 +",
		"price = $100 *",
	} {
		t.Run(line, func(t *testing.T) {
			blocks, err := NewDetector().WithEditingLine(0).DetectBlocks(line)
			if err != nil {
				t.Fatalf("DetectBlocks error = %v", err)
			}
			if len(blocks) != 1 || blocks[0].Type() != BlockCalculation {
				t.Errorf("%q while editing: want one calc block", line)
			}
		})
	}
}

// A half-typed assignment still defines its name, so the line below it
// that reads the name does not cascade into text.
func TestHalfTypedAssignmentRegistersName(t *testing.T) {
	d := NewDetector().WithEditingLine(2)
	source := calcTypingPreamble + "time = number(distance\ntime * 2"
	blocks, err := d.DetectBlocks(source)
	if err != nil {
		t.Fatalf("DetectBlocks error = %v", err)
	}
	if len(blocks) != 1 || blocks[0].Type() != BlockCalculation {
		t.Fatalf("expected one calc block, got %d blocks (first %v)", len(blocks), blocks[0].Type())
	}
}

// Prose that happens to contain ` = ` fails to parse mid-line and must
// stay text even while it is the editing line: the end-of-line rule must
// not over-admit.
func TestAssignmentShapedProseStaysText(t *testing.T) {
	for _, line := range []string{
		"x = the thing we want",
		"note = this is prose",
		"a = b c",
		"Read more about this topic",
		"also *this* is a test",
	} {
		t.Run(line, func(t *testing.T) {
			blocks, err := NewDetector().WithEditingLine(0).DetectBlocks(line)
			if err != nil {
				t.Fatalf("DetectBlocks error = %v", err)
			}
			if len(blocks) != 1 || blocks[0].Type() != BlockText {
				t.Errorf("%q while editing: want one text block", line)
			}
		})
	}
}

// Once the caret leaves, a line that still does not parse is text: the
// hold is for the line being edited, never a permanent classification.
func TestUnfinishedAssignmentIsTextAfterCaretLeaves(t *testing.T) {
	for _, tc := range []struct {
		name    string
		editing int
	}{
		{"no editing line", -1},
		{"caret on another line", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := calcTypingPreamble + "total = see below /"
			blocks, err := NewDetector().WithEditingLine(tc.editing).DetectBlocks(source)
			if err != nil {
				t.Fatalf("DetectBlocks error = %v", err)
			}
			if len(blocks) != 2 || blocks[1].Type() != BlockText {
				t.Fatalf("want calc + text blocks, got %d blocks", len(blocks))
			}
		})
	}
}

// NewDocumentEditing takes a document line (frontmatter included) and
// holds that line only.
func TestNewDocumentEditingCountsFrontmatterLines(t *testing.T) {
	source := "---\nscale: 1\n---\n" + calcTypingPreamble + "time = number(distance / speed"
	held, err := NewDocumentEditing(source, 5)
	if err != nil {
		t.Fatalf("NewDocumentEditing: %v", err)
	}
	if n := len(held.GetBlocks()); n != 1 {
		t.Errorf("caret on the line: %d blocks, want 1 calc block", n)
	}
	left, err := NewDocumentEditing(source, 3)
	if err != nil {
		t.Fatalf("NewDocumentEditing: %v", err)
	}
	if n := len(left.GetBlocks()); n != 2 {
		t.Errorf("caret elsewhere: %d blocks, want calc + text", n)
	}
}
