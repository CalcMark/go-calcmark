package editor

import (
	"fmt"
	"image/color"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestFindGoesToMatchesAsYouType(t *testing.T) {
	s := openTerminal(t, tripBudget, 80, 24)
	s.ctrl('f')
	s.wants("the find bar", "Find:")
	s.input("NIGHT")
	s.isAt("first match, whatever its case", 1, 5)
	s.wants("the count", "1 of 3")
	if got := s.selected(); got != "night" {
		t.Errorf("highlighted %q, want the match", got)
	}

	s.key(tea.KeyEnter)
	s.isAt("Enter goes to the next one", 2, 18)
	s.key(tea.KeyDown)
	s.isAt("so does ↓", 5, 20)
	s.key(tea.KeyEnter)
	s.isAt("round to the first", 1, 5)
	s.key(tea.KeyUp)
	s.isAt("↑ goes back", 5, 20)
	s.wants("the count", "3 of 3")
	if got := s.source(); got != tripBudget {
		t.Errorf("finding changed the document:\n%s", got)
	}
}

func TestFindStartsWhereTheCursorIs(t *testing.T) {
	s := openTerminal(t, tripBudget, 80, 24)
	s.at(3, 0)
	s.ctrl('f')
	s.input("flig")
	s.isAt("the next match, not the first", 3, 12)
	s.key(tea.KeyBackspace, tea.KeyBackspace, tea.KeyBackspace, tea.KeyBackspace)
	s.isAt("nothing to find: back where it began", 3, 0)
	s.input("zzz")
	s.wants("no match", "no match")
	s.isAt("no match: stays put", 3, 0)
}

func TestFindCloses(t *testing.T) {
	s := openTerminal(t, tripBudget, 80, 24)
	s.ctrl('f')
	s.input("ratio")
	s.key(tea.KeyEscape)
	s.hides("closed", "Find:")
	s.isAt("the cursor stays at the match", 4, 5)
	s.typeText("n")
	if got := s.line(4); got != "ration = flights / 0" {
		t.Errorf("typing after find: line 5 is %q", got)
	}
}

// Shortcuts keep working: they close the find bar first.
func TestShortcutsWorkWhileFinding(t *testing.T) {
	s := openTerminal(t, tripBudget, 80, 24)
	s.ctrl('f')
	s.input("food")
	s.ctrl('k')
	s.hides("closed", "Find:")
	if got := s.line(2); strings.HasPrefix(got, "food") {
		t.Errorf("Ctrl+K didn't delete the found line: %q", got)
	}
}

func TestFindRemembersAndTakesTheSelection(t *testing.T) {
	s := openTerminal(t, tripBudget, 80, 24)
	s.ctrl('f')
	s.input("total")
	s.key(tea.KeyEscape)
	s.at(0, 0)
	s.ctrl('f')
	s.key(tea.KeyEnter)
	s.isAt("Enter alone looks for the last text again", 3, 5)
	s.key(tea.KeyEscape)

	s.at(0, 0)
	for range len("flights") {
		s.send(tea.KeyPressMsg{Code: tea.KeyRight, Mod: tea.ModShift})
	}
	s.ctrl('f')
	s.wants("the selected text is what to find", "Find: flights", "1 of 3")
	s.ctrl('f')
	s.wants("Ctrl+F again goes on", "2 of 3")
}

func TestFindPastes(t *testing.T) {
	s := openTerminal(t, tripBudget, 80, 24)
	s.ctrl('f')
	s.send(tea.PasteMsg{Content: "hotel\n"})
	s.isAt("pasted text", 5, 5)
	if got := s.source(); got != tripBudget {
		t.Errorf("the paste went into the document:\n%s", got)
	}
}

// Every match on screen is marked, also in the second row of a wrapped line.
func TestFindMarksEveryMatchOnScreen(t *testing.T) {
	long := strings.Repeat("word ", 12) + "needle"
	s := openTerminal(t, "needle one\n"+long+"\nlast needle\n", 80, 24)
	s.ctrl('f')
	s.input("needle")
	if got := s.shown(func(_ color.Color, underlined bool) bool { return underlined }); got != "needle\nneedle" {
		t.Errorf("marked %q, want the two other matches", got)
	}
}

func TestGoToLine(t *testing.T) {
	var doc strings.Builder
	for i := range 200 {
		fmt.Fprintf(&doc, "v%d = %d\n", i+1, i+1)
	}
	s := openTerminal(t, doc.String(), 80, 24)
	s.ctrl('l')
	s.wants("the prompt", "Go to line:", "200")
	s.input("1x5")
	s.key(tea.KeyEnter)
	s.isAt("only digits count", 14, 0)
	s.hides("closed", "Go to line:")
	s.wants("on screen", "v15 = 15")

	s.ctrl('l')
	s.input("9999")
	s.key(tea.KeyEnter)
	s.isAt("past the end goes to the last line", 199, 0)
	s.wants("on screen", "v200 = 200")

	s.ctrl('l')
	s.input("3")
	s.key(tea.KeyEscape)
	s.isAt("Esc stays", 199, 0)
}
