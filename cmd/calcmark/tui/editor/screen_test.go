package editor

import (
	"image/color"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Rows and columns of the screen: the header is row 0, and a source line starts
// after its number and a gap.
const firstSourceRow, firstSourceCol = 1, 5

// screenCol is where text starts in a row of the screen.
func screenCol(row, text string) int {
	before, _, _ := strings.Cut(row, text)
	return ansi.StringWidth(before)
}

// ctrl presses a key with Ctrl held.
func (s *terminal) ctrl(code rune) {
	s.send(tea.KeyPressMsg{Code: code, Mod: tea.ModCtrl})
}

// input types without a pause.
func (s *terminal) input(text string) {
	for _, r := range text {
		s.send(tea.KeyPressMsg{Code: r, Text: string(r)})
	}
}

// selection is the selected text.
func (s *terminal) selection() string {
	m := s.m.(Model)
	return m.GetSelectedText()
}

// line is a 0-based line of the document.
func (s *terminal) line(i int) string {
	m := s.m.(Model)
	return m.GetLines()[i]
}

// at moves the cursor to a 0-based line and column with the arrow keys.
func (s *terminal) at(line, col int) {
	s.t.Helper()
	s.send(tea.KeyPressMsg{Code: tea.KeyHome, Mod: tea.ModCtrl})
	for range line {
		s.key(tea.KeyDown)
	}
	s.key(tea.KeyHome)
	for range col {
		s.key(tea.KeyRight)
	}
	s.isAt("setup", line, col)
}

// isAt checks the cursor's 0-based line and column.
func (s *terminal) isAt(why string, line, col int) {
	s.t.Helper()
	m := s.m.(Model)
	if m.cursorLine != line || m.cursorCol != col {
		s.t.Errorf("%s: the cursor is at line %d col %d, want line %d col %d", why, m.cursorLine, m.cursorCol, line, col)
	}
}

// shown returns the text in the cells whose style passes, row by row.
func (s *terminal) shown(pass func(bg color.Color, underlined bool) bool) string {
	m := s.m.(Model)
	canvas := lipgloss.NewCanvas(m.width, m.height)
	canvas.Compose(lipgloss.NewLayer(m.View().Content))
	var rows []string
	for y := range m.height {
		var row strings.Builder
		for x := range m.width {
			if c := canvas.CellAt(x, y); c != nil && pass(c.Style.Bg, c.Style.Underline != 0) {
				row.WriteString(c.Content)
			}
		}
		if row.Len() > 0 {
			rows = append(rows, row.String())
		}
	}
	return strings.Join(rows, "\n")
}

// selected returns the text drawn as selected.
func (s *terminal) selected() string {
	want := selectionStyle().GetBackground()
	return s.shown(func(bg color.Color, _ bool) bool { return sameColor(bg, want) })
}

func sameColor(a, b color.Color) bool {
	if a == nil || b == nil {
		return false
	}
	ar, ag, ab, _ := a.RGBA()
	br, bg, bb, _ := b.RGBA()
	return ar == br && ag == bg && ab == bb
}

// A line that wraps is drawn in pieces. The selection covers the same text in
// each piece as it does in the line.
func TestSelectionOnAWrappedLineCoversTheSelectedText(t *testing.T) {
	long := strings.Repeat("word ", 12) + "chosen tail"
	s := openTerminal(t, long+"\nnext line\n", 80, 24)
	s.at(0, 60)
	s.send(tea.KeyPressMsg{Code: tea.KeyDown, Mod: tea.ModShift})
	if got, want := s.selected(), "chosen tail\nnext line"; got != want {
		t.Errorf("highlighted %q, want %q", got, want)
	}
}
