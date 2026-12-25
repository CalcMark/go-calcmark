package editor

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func (s *terminal) click(x, y int, mod tea.KeyMod) {
	s.send(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft, Mod: mod}, tea.MouseReleaseMsg{X: x, Y: y, Button: tea.MouseLeft})
}

func (s *terminal) drag(x, y, toX, toY int) {
	s.send(
		tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft},
		tea.MouseMotionMsg{X: toX, Y: toY, Button: tea.MouseLeft},
		tea.MouseReleaseMsg{X: toX, Y: toY, Button: tea.MouseLeft})
}

func TestClickPlacesTheCursor(t *testing.T) {
	s := openTerminal(t, tripBudget, 80, 24)
	s.click(firstSourceCol+4, firstSourceRow+3, 0)
	s.isAt("the clicked character", 3, 4)
	s.click(firstSourceCol+30, firstSourceRow+1, 0)
	s.isAt("past the end of the line", 1, len("nights = 4"))
	s.click(1, firstSourceRow+4, 0)
	s.isAt("on the line number", 4, 0)
	s.click(firstSourceCol, firstSourceRow+15, 0)
	s.isAt("below the text: the end of the document", 5, len("hotel = $135 * nights"))
	s.click(60, firstSourceRow+2, 0)
	s.isAt("on a result: its line", 2, 0)
	s.click(10, 0, 0)
	s.click(10, 22, 0)
	s.isAt("the header and the footer aren't text", 2, 0)
	if s.m.(Model).IsModified() {
		t.Error("clicking changed the document")
	}
}

// What you see under the pointer is where the cursor goes: after scrolling, on
// the second row of a wrapped line, and beside wide characters.
func TestClickFindsTheTextUnderThePointer(t *testing.T) {
	var doc strings.Builder
	for i := range 100 {
		fmt.Fprintf(&doc, "v%d = %d\n", i+1, i+1)
	}
	s := openTerminal(t, doc.String(), 80, 24)
	s.send(tea.KeyPressMsg{Code: tea.KeyEnd, Mod: tea.ModCtrl})
	for y, row := range s.lines() {
		if strings.Contains(row, "v90 = 90") {
			s.click(firstSourceCol+2, y, 0)
		}
	}
	s.isAt("a scrolled document", 89, 2)

	s = openTerminal(t, "first\n"+strings.Repeat("word ", 12)+"needle\n", 80, 24)
	for y, row := range s.lines() {
		if strings.Contains(row, "needle") {
			s.click(screenCol(row, "needle")+3, y, 0)
			break
		}
	}
	s.isAt("a wrapped line", 1, 63)

	s = openTerminal(t, "日本 text\n", 80, 24)
	s.click(firstSourceCol+5, firstSourceRow, 0)
	s.isAt("after two wide characters and a space", 0, 3)
}

func TestTypingSurvivesAClick(t *testing.T) {
	s := openTerminal(t, tripBudget, 80, 24)
	s.at(0, 14)
	s.input("0")
	s.click(firstSourceCol, firstSourceRow+4, 0)
	if got := s.line(0); got != "flights = $6400" {
		t.Errorf("line 1 is %q after typing and clicking away", got)
	}
}

func TestDragSelects(t *testing.T) {
	s := openTerminal(t, tripBudget, 80, 24)
	s.drag(firstSourceCol+7, firstSourceRow+2, firstSourceCol+15, firstSourceRow+2)
	if got := s.selected(); got != "$60 * nig" && got != "$60 * ni" {
		t.Errorf("dragging selected %q", got)
	}
	s.click(firstSourceCol, firstSourceRow, 0)
	if got := s.selection(); got != "" {
		t.Errorf("a click leaves %q selected", got)
	}
	s.click(firstSourceCol+2, firstSourceRow+1, tea.ModShift)
	if got := s.selection(); got != "flights = $640\nni" {
		t.Errorf("Shift+click selected %q", got)
	}
}

func TestDragPastTheEdgeScrolls(t *testing.T) {
	var doc strings.Builder
	for i := range 100 {
		fmt.Fprintf(&doc, "v%d = %d\n", i+1, i+1)
	}
	s := openTerminal(t, doc.String(), 80, 24)
	s.send(tea.MouseClickMsg{X: firstSourceCol, Y: 2, Button: tea.MouseLeft})
	before := s.m.(Model).cursorLine
	for range 40 {
		s.send(tea.MouseMotionMsg{X: firstSourceCol, Y: 23, Button: tea.MouseLeft})
		_ = s.text()
	}
	if m := s.m.(Model); m.cursorLine < before+35 || !strings.HasPrefix(s.selection(), "v2 = 2\n") {
		t.Errorf("dragging below the pane reached line %d", m.cursorLine+1)
	}
}

func TestDoubleClickSelectsAWord(t *testing.T) {
	s := openTerminal(t, tripBudget, 80, 24)
	s.click(firstSourceCol+17, firstSourceRow+5, 0)
	s.click(firstSourceCol+17, firstSourceRow+5, 0)
	if got := s.selection(); got != "nights" {
		t.Errorf("a double click selected %q", got)
	}
}

func TestCtrlClickGoesToTheDefinition(t *testing.T) {
	s := openTerminal(t, tripBudget, 80, 24)
	s.click(firstSourceCol+17, firstSourceRow+5, tea.ModCtrl)
	s.isAt("where nights is defined", 1, 0)
}

func TestClickClosesTheCompletionAndLeavesDialogsAlone(t *testing.T) {
	s := openTerminal(t, tripBudget+"\n", 80, 24)
	s.at(6, 0)
	s.typeText("flig")
	s.click(firstSourceCol, firstSourceRow, 0)
	s.isAt("the click", 0, 0)
	if got := s.m.(Model).Mode(); got != StateDefault {
		t.Errorf("still in %v", got)
	}
	s.ctrl('h')
	s.click(firstSourceCol, firstSourceRow+3, 0)
	if got := s.m.(Model).Mode(); got != StateCommandMenu {
		t.Errorf("a click behind the menu closed it: %v", got)
	}
	s.isAt("the cursor stays", 0, 0)
}
