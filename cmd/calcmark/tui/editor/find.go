package editor

import (
	"fmt"
	"image/color"
	"slices"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/CalcMark/go-calcmark/v2/cmd/calcmark/config/theme"
	"github.com/CalcMark/go-calcmark/v2/cmd/calcmark/tui/components"
)

// position is a 0-based line and column in the document.
type position struct{ line, col int }

func (p position) before(q position) bool {
	return p.line < q.line || p.line == q.line && p.col < q.col
}

// findState is the find bar's text and where the document has it.
type findState struct {
	query   string
	last    string // What the bar looked for before it was closed
	from    position
	matches []position
}

// findMatches lists where query is in lines, whatever its case. Matches don't
// overlap.
func findMatches(lines []string, query string) []position {
	want := foldRunes(query)
	if len(want) == 0 {
		return nil
	}
	var found []position
	for i, line := range lines {
		runes := foldRunes(line)
		for col := 0; col+len(want) <= len(runes); {
			if slices.Equal(runes[col:col+len(want)], want) {
				found = append(found, position{i, col})
				col += len(want)
				continue
			}
			col++
		}
	}
	return found
}

// foldRunes lowers each rune of s, so that columns stay the same.
func foldRunes(s string) []rune {
	runes := []rune(s)
	for i, r := range runes {
		runes[i] = unicode.ToLower(r)
	}
	return runes
}

// enterFind opens the find bar. Text selected on one line is what to find.
func (m Model) enterFind() (tea.Model, tea.Cmd) {
	m.openBar(StateFind)
	query := ""
	from := position{m.cursorLine, m.cursorCol}
	if startLine, startCol, endLine, _ := m.GetSelectionRange(); startLine >= 0 && startLine == endLine {
		query = m.GetSelectedText()
		from = position{startLine, startCol}
	}
	m.find.from = from
	m.searchFor(query)
	return m, nil
}

// searchFor goes to the first match for query at or after where finding began,
// or back there when there is none.
func (m *Model) searchFor(query string) {
	m.find.query = query
	m.find.matches = findMatches(m.GetLines(), query)
	if query != "" {
		m.find.last = query
	}
	if len(m.find.matches) == 0 {
		m.ClearSelection()
		m.moveTo(m.find.from.line, m.find.from.col)
		return
	}
	next := slices.IndexFunc(m.find.matches, func(p position) bool { return !p.before(m.find.from) })
	m.goToMatch(max(next, 0)) // none after: round to the first
}

func (m *Model) goToMatch(i int) {
	p := m.find.matches[i]
	m.selectText(p.line, p.col, runeLen(m.find.query))
}

// current is the index of the match that ends at the cursor, or -1.
func (f findState) current(line, col int) int {
	return slices.Index(f.matches, position{line, col - runeLen(f.query)})
}

func (m *Model) stepMatch(step int) {
	if m.find.query == "" {
		m.searchFor(m.find.last)
		return
	}
	if n := len(m.find.matches); n > 0 {
		m.goToMatch((m.find.current(m.cursorLine, m.cursorCol) + step + n) % n)
	}
}

func (m *Model) handleFindKey(msg tea.KeyPressMsg) bool {
	switch msg.String() {
	case "enter", "down", "ctrl+f":
		m.stepMatch(1)
	case "shift+enter", "up":
		m.stepMatch(-1)
	case "esc":
		m.closeBar()
		m.ClearSelection()
	case "backspace":
		if runes := []rune(m.find.query); len(runes) > 0 {
			m.searchFor(string(runes[:len(runes)-1]))
		}
	default:
		if msg.Text == "" {
			return false
		}
		m.searchFor(m.find.query + msg.Text)
	}
	return true
}

func (f findState) bar(line, col int) *components.Bar {
	status := ""
	switch {
	case f.query == "" && f.last != "":
		status = "Enter finds " + f.last + " again"
	case f.query != "" && len(f.matches) == 0:
		status = "no match"
	case f.query != "":
		status = fmt.Sprintf("%d of %d", f.current(line, col)+1, len(f.matches))
	}
	return &components.Bar{
		Title: "Find:", Input: f.query, Typing: true, Status: status,
		Keys: "Enter or ↓ next · ↑ previous · Esc close",
	}
}

// renderSourceText draws a row of the source pane: tinted, with the selection
// and, while finding, the other matches marked.
func (m Model) renderSourceText(sl sourceLine, fg, bg color.Color) string {
	if m.mode != StateFind || len(m.find.matches) == 0 || sl.sourceLineIdx == m.cursorLine {
		return m.renderLineWithSelection(sl.sourceLineIdx, sl.startCol, sl.content, fg, bg)
	}
	first, _ := slices.BinarySearchFunc(m.find.matches, sl.sourceLineIdx, func(p position, line int) int { return p.line - line })
	runes := []rune(sl.content)
	plain := lipgloss.NewStyle().Foreground(fg).Background(bg)
	marked := plain.Foreground(theme.TextBright).Bold(true).Underline(true)
	out, done := "", 0
	for _, p := range m.find.matches[first:] {
		if p.line != sl.sourceLineIdx {
			break
		}
		// The part of the match in this row of a line that wraps
		start := max(p.col-sl.startCol, done)
		end := min(p.col-sl.startCol+runeLen(m.find.query), len(runes))
		if start >= end {
			continue
		}
		out += plain.Render(string(runes[done:start])) + marked.Render(string(runes[start:end]))
		done = end
	}
	return out + plain.Render(string(runes[done:]))
}
