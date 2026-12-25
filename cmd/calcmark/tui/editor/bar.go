package editor

import (
	"fmt"
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"github.com/CalcMark/go-calcmark/v2/cmd/calcmark/tui/components"
)

// bar.go runs the tools that take over the panel while the document stays in
// view: find, go to line and adjust a number.

// barOpen reports whether one of these tools is open.
func (m *Model) barOpen() bool {
	return m.mode == StateFind || m.mode == StateGoToLine || m.mode == StateAdjust
}

// openBar readies the document for a tool: typing that still waits reaches it.
func (m *Model) openBar(mode InputState) {
	m.loadCurrentLineIntoEditBuffer()
	m.flushTyping()
	m.typedLine = noTypedLine
	m.undoBoundary()
	m.mode = mode
}

// closeBar goes back to editing, keeping what the tool did.
func (m *Model) closeBar() {
	if m.mode == StateAdjust {
		m.recordAdjusted()
	}
	m.mode = StateDefault
}

func (m Model) bar() *components.Bar {
	switch m.mode {
	case StateFind:
		return m.find.bar(m.cursorLine, m.cursorCol)
	case StateAdjust:
		return m.adjust.bar()
	}
	return &components.Bar{
		Title: "Go to line:", Input: m.goToLine, Typing: true,
		Status: fmt.Sprintf("of %d", m.TotalLines()),
		Keys:   "Enter go · Esc close",
	}
}

// handleBarKey gives a key to the open tool. handled is false when the key
// isn't the tool's: it is closed then, and the key is still to be acted on.
func (m Model) handleBarKey(msg tea.KeyPressMsg) (next Model, handled bool) {
	switch m.mode {
	case StateFind:
		handled = m.handleFindKey(msg)
	case StateGoToLine:
		handled = m.handleGoToLineKey(msg)
	case StateAdjust:
		handled = m.handleAdjustKey(msg)
	}
	if handled {
		return m, true
	}
	m.closeBar()
	switch msg.String() {
	case "ctrl+c":
		// Copies what is highlighted. With nothing highlighted it only closes
		// the tool, rather than the editor.
		return m, !m.HasSelection()
	case "ctrl+x", "super+c", "super+x":
	default:
		m.ClearSelection()
	}
	return m, false
}

// pasteIntoBar gives the first line of pasted text to the open tool.
func (m Model) pasteIntoBar(text string) (tea.Model, tea.Cmd) {
	line, _, _ := strings.Cut(strings.TrimLeft(stripANSI(text), "\r\n"), "\n")
	line = strings.TrimRight(line, "\r")
	switch m.mode {
	case StateFind:
		m.searchFor(m.find.query + line)
	case StateGoToLine:
		m.goToLine = addDigits(m.goToLine, line)
	default:
		m.closeBar()
		return m.handleBracketedPaste(text) // over the highlighted number
	}
	return m, nil
}

// moveTo puts the cursor at a 0-based line and column, saving the line it leaves.
func (m *Model) moveTo(line, col int) {
	m.loadCurrentLineIntoEditBuffer()
	line = max(0, min(line, m.TotalLines()-1))
	if line != m.cursorLine {
		m.saveCurrentLineAndMoveTo(line)
	}
	m.cursorCol = max(0, min(col, runeLen(m.editBuf)))
}

// selectText moves to a stretch of a line and selects it.
func (m *Model) selectText(line, col, length int) {
	m.moveTo(line, col)
	m.SetSelectionAnchor()
	m.cursorCol = min(col+length, runeLen(m.editBuf))
}

// replaceOnLine writes text over the runes from start to end of the cursor line
// and calculates the document.
func (m *Model) replaceOnLine(start, end int, text string) {
	m.loadCurrentLineIntoEditBuffer()
	runes := []rune(m.editBuf)
	m.editBuf = string(runes[:start]) + text + string(runes[end:])
	m.transitionToProcessing()
	m.loadCurrentLineIntoEditBuffer()
	m.cursorCol = start + runeLen(text)
}

// ========================================
// Go to line
// ========================================

func (m Model) enterGoToLine() (tea.Model, tea.Cmd) {
	m.ClearSelection()
	m.openBar(StateGoToLine)
	m.goToLine = ""
	return m, nil
}

// maxLineDigits keeps the number typed within an int.
const maxLineDigits = 9

func addDigits(number, text string) string {
	for _, r := range text {
		if r >= '0' && r <= '9' && len(number) < maxLineDigits {
			number += string(r)
		}
	}
	return number
}

func (m *Model) handleGoToLineKey(msg tea.KeyPressMsg) bool {
	switch key := msg.String(); key {
	case "enter":
		line := 0
		for _, digit := range m.goToLine {
			line = line*10 + int(digit-'0')
		}
		if m.goToLine != "" {
			m.moveTo(line-1, 0)
		}
		m.closeBar()
	case "esc":
		m.closeBar()
	case "backspace":
		m.goToLine = m.goToLine[:max(len(m.goToLine)-1, 0)]
	default:
		if msg.Text == "" {
			return false
		}
		m.goToLine = addDigits(m.goToLine, msg.Text)
	}
	return true
}

// isNameRune reports whether r can be part of a variable's name.
func isNameRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}

// nameAt returns the runes of the name at col: the one it is in or just after.
func nameAt(runes []rune, col int) (start, end int) {
	start = min(col, len(runes))
	end = start
	for start > 0 && isNameRune(runes[start-1]) {
		start--
	}
	for end < len(runes) && isNameRune(runes[end]) {
		end++
	}
	return start, end
}
