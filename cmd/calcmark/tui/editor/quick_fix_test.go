package editor

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestOneKeyFixesTheLine(t *testing.T) {
	s := openTerminal(t, tripBudget, 80, 24)
	s.key(tea.KeyDown, tea.KeyDown)
	s.wants("the offer", "Ctrl+R changes it to nights")
	s.ctrl('r')
	s.wants("fixed", "food = $60 * nights", "$240.00", "$880.00")
	s.hides("no error left on the line", `undefined variable "night"`)
	s.ctrl('z')
	if got := s.source(); got != tripBudget {
		t.Errorf("one undo doesn't bring the line back:\n%s", got)
	}
	s.ctrl('y')
	s.wants("redo", "food = $60 * nights")
}

func TestNothingToFix(t *testing.T) {
	s := openTerminal(t, tripBudget, 80, 24)
	s.ctrl('r')
	s.wants("a line without an error", "No fix for this line")
	s.at(3, 0)
	s.hides("a blocked line has nothing to change", "Ctrl+R")
	s.ctrl('r')
	s.wants("it says where to look", "Fix line 3 first")
	if got := s.source(); got != tripBudget {
		t.Errorf("the document changed:\n%s", got)
	}
}

// The fix goes to what is on screen, not to what was evaluated last.
func TestFixAfterTyping(t *testing.T) {
	s := openTerminal(t, "nights = 4\n\n", 80, 24)
	s.key(tea.KeyDown)
	s.typeText("x = night")
	s.key(tea.KeyEscape)
	s.pause()
	s.ctrl('r')
	if got := s.line(1); got != "x = nights" {
		t.Errorf("fixed to %q", got)
	}
}
