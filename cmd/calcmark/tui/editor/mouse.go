package editor

import (
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/mattn/go-runewidth"
)

// sourceGutterWidth is the line number and the gap before the text.
const sourceGutterWidth = 5

// doubleClickTime is how soon a second click on the same character selects its word.
const doubleClickTime = 400 * time.Millisecond

type mouseState struct {
	dragging  bool
	clicked   position
	clickedAt time.Time
}

// pointed is what the mouse is over.
type pointed struct {
	position
	row    int  // Rows from the first of the pane: negative above it
	inPane bool // Whether the row is one of the panes'
}

// pointAt finds the text under a cell of the screen. While dragging, a cell
// beside the text counts as its nearest end; a click on a result is its line.
func (m *Model) pointAt(x, y int, dragging bool) pointed {
	results := m.GetLineResults()
	l := m.layout(results)
	aligned := m.computeAlignedPanes(l.leftContentWidth, l.rightWidth, results)
	rows := aligned.sourceLines
	p := pointed{row: y - 1} // The header is row 0.
	p.inPane = p.row >= 0 && p.row < l.paneContentHeight
	top := m.computeVisualScroll(aligned, l.paneContentHeight)
	i := top + max(0, min(p.row, l.paneContentHeight-1))
	if i >= len(rows) {
		p.line = max(m.TotalLines()-1, 0)
		p.col = runeLen(m.lineText(p.line))
		return p
	}

	sl := rows[i]
	p.line = sl.sourceLineIdx
	switch {
	case x < sourceGutterWidth || x >= l.leftContentWidth && !dragging:
		return p
	case sl.isPadding:
		p.col = runeLen(m.lineText(p.line))
		return p
	}
	runes := []rune(sl.content)
	col, cells := 0, sourceGutterWidth
	for col < len(runes) {
		cells += runewidth.RuneWidth(runes[col])
		if x < cells {
			break
		}
		col++
	}
	if wraps := i+1 < len(rows) && rows[i+1].isWrapped; wraps && col == len(runes) {
		col = max(col-1, 0) // The place after the last character is on the next row.
	}
	p.col = sl.startCol + col
	return p
}

// lineText is a line as it shows, typing included.
func (m *Model) lineText(line int) string {
	if line == m.cursorLine && m.editBufLoaded {
		return m.editBuf
	}
	if lines := m.GetLines(); line < len(lines) {
		return lines[line]
	}
	return ""
}

// handleMouseClick places the cursor. Shift extends the selection, Ctrl goes to
// the definition of the name, and a second click selects the word.
func (m Model) handleMouseClick(msg tea.MouseClickMsg) (tea.Model, tea.Cmd) {
	if msg.Button != tea.MouseLeft || !m.showsSource() {
		return m, nil
	}
	p := m.pointAt(msg.X, msg.Y, false)
	if !p.inPane {
		return m, nil
	}
	if m.barOpen() {
		m.closeBar()
		m.ClearSelection()
	}
	if m.mode == StateAutocomplete {
		m.exitAutocomplete()
	}
	m.statusMsg = ""
	m.statusIsErr = false

	again := p.position == m.mouse.clicked && time.Since(m.mouse.clickedAt) < doubleClickTime
	m.mouse = mouseState{dragging: true, clicked: p.position, clickedAt: time.Now()}
	m.prepareNavigation(msg.Mod.Contains(tea.ModShift))
	m.moveTo(p.line, p.col)

	switch {
	case msg.Mod.Contains(tea.ModCtrl):
		m.mouse = mouseState{}
		return m.handleGoToDefinition()
	case again && msg.Mod == 0:
		m.mouse = mouseState{}
		start, end := nameAt([]rune(m.editBuf), m.cursorCol)
		m.flushTyping()
		m.selectText(m.cursorLine, start, end-start)
	}
	return m, nil
}

// handleMouseMotion selects from the click to the pointer. Past the top or the
// bottom it goes on line by line, which scrolls.
func (m Model) handleMouseMotion(msg tea.MouseMotionMsg) (tea.Model, tea.Cmd) {
	if !m.mouse.dragging || msg.Button != tea.MouseLeft || !m.showsSource() {
		return m, nil
	}
	p := m.pointAt(msg.X, msg.Y, true)
	switch {
	case p.row < 0:
		p.position = position{p.line - 1, 0}
	case !p.inPane:
		p.position = position{p.line + 1, p.col}
	}
	if p.position == (position{m.cursorLine, m.cursorCol}) {
		return m, nil
	}
	m.prepareNavigation(true)
	m.moveTo(p.line, p.col)
	return m, nil
}

// showsSource reports whether the source is on screen, with nothing over it that
// takes the clicks.
func (m *Model) showsSource() bool {
	return m.ShowSource() && (m.mode == StateDefault || m.mode == StateAutocomplete || m.barOpen())
}
