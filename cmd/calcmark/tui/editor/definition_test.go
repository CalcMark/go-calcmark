package editor

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestGoToDefinition(t *testing.T) {
	for name, press := range map[string]tea.KeyPressMsg{
		"F12":    {Code: tea.KeyF12},
		"Ctrl+]": {Code: ']', Mod: tea.ModCtrl},
	} {
		t.Run(name, func(t *testing.T) {
			s := openTerminal(t, tripBudget, 80, 24)
			s.at(5, 18) // hotel = $135 * ni|ghts
			s.send(press)
			s.isAt("the line that defines nights", 1, 0)
			s.wants("the way back", "goes back")
			s.send(press)
			s.isAt("back where it was", 5, 18)
		})
	}
}

func TestDefinitionIsTheOneTheLineReads(t *testing.T) {
	s := openTerminal(t, "a = 1\nb = a\na = 2\nc = a\n", 80, 24)
	s.at(1, 4)
	s.ctrl(']')
	s.isAt("the definition above, not the later one", 0, 0)
}

func TestDefinitionInFrontmatter(t *testing.T) {
	s := openTerminal(t, "---\nglobals:\n  tax: 0.2\n---\nprice = 10\ntotal = price * @globals.tax\n", 80, 24)
	s.at(5, 27)
	s.ctrl(']')
	s.isAt("the global's line", 2, 2)
}

func TestNothingToGoTo(t *testing.T) {
	s := openTerminal(t, tripBudget, 80, 24)
	s.at(2, 16) // night, which nothing defines
	s.ctrl(']')
	s.isAt("stays", 2, 16)
	s.wants("says why", `"night" isn't defined`)
	s.at(0, 12)
	s.ctrl(']')
	s.wants("a number has no definition", "No name here")
}
