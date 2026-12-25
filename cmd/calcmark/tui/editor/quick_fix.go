package editor

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"github.com/CalcMark/go-calcmark/v2/lsp"
)

// lineFix replaces the runes from start to end of a line.
type lineFix struct {
	start, end int
	text       string
}

// fixFor returns the one change that r's error suggests, the same one that the
// language server offers.
func fixFor(r LineResult) (lineFix, bool) {
	start, end := errorSpan(r)
	if start == end {
		return lineFix{}, false
	}
	text, ok := lsp.SuggestedFix(*r.Diagnostic)
	return lineFix{start, end, text}, ok
}

// handleQuickFix makes the change suggested for the cursor line's error.
func (m Model) handleQuickFix() (tea.Model, tea.Cmd) {
	m.prepareNavigation(false)
	m.flushTyping()
	results := m.GetLineResults()
	if m.cursorLine >= len(results) {
		return m, nil
	}
	r := results[m.cursorLine]
	if r.IsBlocked && r.CauseLine > 0 {
		m.statusMsg = fmt.Sprintf("Fix line %d first", r.CauseLine)
		return m, nil
	}
	fix, ok := fixFor(r)
	if !ok {
		m.statusMsg = "No fix for this line"
		return m, nil
	}
	old := string([]rune(m.editBuf)[fix.start:fix.end])
	op := EditOperation{
		Type: OpReplace, Line: m.cursorLine, Col: fix.start, OldText: old, NewText: fix.text,
		CursorLine: m.cursorLine, CursorCol: m.cursorCol, ScrollOffset: m.scrollOffset,
	}
	m.replaceOnLine(fix.start, fix.end, fix.text)
	m.undoManager.AddOperation(op)
	m.undoBoundary()
	m.statusMsg = fmt.Sprintf("Changed %s to %s", old, fix.text)
	return m, nil
}
