package editor

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestAdjustANumberAndWatchTheResults(t *testing.T) {
	s := openTerminal(t, "nights = 4\nfood = $60 * nights\n", 80, 24)
	s.ctrl('u')
	if got := s.selected(); got != "4" {
		t.Errorf("highlighted %q, want the number", got)
	}
	s.wants("what the keys do", "Adjust 4", "step 1", "Enter keep", "Esc")
	s.key(tea.KeyUp, tea.KeyUp)
	s.wants("results move with it", "nights = 6", "$360.00")
	s.key(tea.KeyLeft, tea.KeyUp)
	s.wants("a bigger step", "nights = 16", "step 10", "$960.00")
	s.key(tea.KeyRight, tea.KeyRight, tea.KeyDown)
	s.wants("a smaller step", "nights = 15.9", "step 0.1")
	s.key(tea.KeyEnter)
	s.hides("done", "Adjust ")
	if got := s.selection(); got != "" {
		t.Errorf("%q is still selected", got)
	}
	s.ctrl('z')
	s.wants("one undo takes it all back", "nights = 4", "$240.00")
	s.ctrl('y')
	s.wants("redo", "nights = 15.9")
}

func TestEscapePutsTheNumberBack(t *testing.T) {
	const doc = "nights = 4\nfood = $60 * nights\n"
	s := openTerminal(t, doc, 80, 24)
	s.at(0, 3)
	s.ctrl('u')
	s.key(tea.KeyUp, tea.KeyUp, tea.KeyEscape)
	s.wants("restored", "$240.00")
	s.isAt("where the cursor was", 0, 3)
	if modified := s.m.(Model).IsModified(); s.source() != doc || modified {
		t.Errorf("modified %v:\n%s", modified, s.source())
	}
	s.ctrl('z')
	s.wants("nothing was recorded", "Nothing to undo")
}

// Any other key keeps the number and does what it always does.
func TestOtherKeysKeepTheNumber(t *testing.T) {
	s := openTerminal(t, "nights = 4\nfood = $60 * nights\n", 80, 24)
	s.ctrl('u')
	s.key(tea.KeyUp)
	s.typeText("0")
	s.wants("typing goes on after the number", "nights = 50", "$3,000.00")
}

// The number under the cursor, else the next on the line, else the one before.
func TestWhichNumberIsAdjusted(t *testing.T) {
	const line = "r = compound($1,000, 5%, 3 years)"
	for _, c := range []struct {
		col  int
		want string
	}{
		{0, "r = compound($1,100, 5%, 3 years)"},
		{17, "r = compound($1,100, 5%, 3 years)"},
		{20, "r = compound($1,000, 6%, 3 years)"},
		{23, "r = compound($1,000, 5%, 4 years)"},
		{33, "r = compound($1,000, 5%, 4 years)"},
	} {
		s := openTerminal(t, line+"\n", 80, 24)
		s.at(0, c.col)
		s.send(tea.KeyPressMsg{Code: tea.KeyUp, Mod: tea.ModCtrl})
		if got := s.line(0); got != c.want {
			t.Errorf("from column %d: %q, want %q", c.col, got, c.want)
		}
	}
}

func TestAdjustKeepsHowTheNumberIsWritten(t *testing.T) {
	for _, c := range []struct{ line, up, down string }{
		{"a = 640", "a = 650", "a = 630"},
		{"a = 100", "a = 110", "a = 90"},
		{"a = 9", "a = 10", "a = 8"},
		{"a = 0", "a = 1", "a = 0"},
		{"a = 0.05", "a = 0.06", "a = 0.04"},
		{"a = 1.50", "a = 1.60", "a = 1.40"},
		{"a = $9,900", "a = $10,000", "a = $9,800"},
		{"a = 999,900", "a = 1,000,000", "a = 999,800"},
		{"a = 1.5M", "a = 1.6M", "a = 1.4M"},
		{"a = 12kg", "a = 13kg", "a = 11kg"},
		{"a = 1_200 km", "a = 1_300 km", "a = 1_100 km"},
	} {
		for key, want := range map[rune]string{tea.KeyUp: c.up, tea.KeyDown: c.down} {
			s := openTerminal(t, c.line+"\n", 80, 24)
			s.send(tea.KeyPressMsg{Code: key, Mod: tea.ModCtrl})
			if got := s.line(0); got != want {
				t.Errorf("%q became %q, want %q", c.line, got, want)
			}
		}
	}
}

func TestAdjustAGlobal(t *testing.T) {
	s := openTerminal(t, "---\nglobals:\n  tax: 0.2\n---\ntotal = $100 * @globals.tax\n", 80, 24)
	s.at(2, 0)
	s.ctrl('u')
	s.key(tea.KeyUp)
	s.wants("the global and what reads it", "tax: 0.3", "$30.00")
}

func TestLinesWithoutANumber(t *testing.T) {
	s := openTerminal(t, "# Trip in 2027\n\nnights = 4\nd = Jan 3, 2027\n", 80, 24)
	for _, line := range []int{0, 1, 3} {
		s.at(line, 0)
		s.ctrl('u')
		s.wants("nothing to adjust", "No number to adjust")
		if got := s.m.(Model).Mode(); got != StateDefault {
			t.Errorf("line %d: in %v", line+1, got)
		}
	}
}
