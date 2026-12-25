package editor

import (
	"image/color"
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/CalcMark/go-calcmark/v2/cmd/calcmark/config/theme"
)

// line_errors.go decides which errors to show, and when. Three rules keep them
// calm: a line still being typed isn't flagged, a line that only fails because
// of another one says so, and only root causes are counted.

// noTypedLine is the value of Model.typedLine when nothing is being typed.
const noTypedLine = -1

// holdsErrors reports whether errors on the cursor line are kept quiet: while
// typing hasn't paused, while a completion is offered, and while a call has no
// closing parenthesis yet.
func (m *Model) holdsErrors() bool {
	if m.typedLine != m.cursorLine {
		return false
	}
	return !m.typingPaused || m.autocompleteState.Visible || hasOpenCall(m.editBuf)
}

// hasOpenCall reports whether line opens more parentheses than it closes.
func hasOpenCall(line string) bool {
	return strings.Count(line, "(") > strings.Count(line, ")")
}

// linkErrors fills in what connects errors to each other: the line that each
// blocked line waits for, and the errors to hold back while typing. Lines that
// wait for a held line are held with it. failedAt gives the 1-based line that
// failed to define a variable.
func (m *Model) linkErrors(results []LineResult, failedAt map[string]int) {
	holding := m.holdsErrors()
	for i := range results {
		r := &results[i]
		if r.Error == "" {
			continue
		}
		r.Held = holding && i == m.cursorLine
		if !r.IsBlocked {
			continue
		}
		r.BlockedBy = extractVarFromUndefinedError(r.Error)
		cause := failedAt[r.BlockedBy]
		if cause == 0 || cause > i {
			continue
		}
		direct := results[cause-1]
		r.Held = r.Held || direct.Held
		if direct.IsBlocked && direct.CauseLine > 0 {
			cause = direct.CauseLine
		}
		r.CauseLine = cause
	}
}

// isRootError reports whether r is an error to fix on its own line.
func (r LineResult) isRootError() bool {
	return r.Error != "" && !r.IsBlocked && !r.Held
}

// countRootErrors is how many errors there are to fix.
func countRootErrors(results []LineResult) int {
	n := 0
	for i := range results {
		if results[i].isRootError() {
			n++
		}
	}
	return n
}

// handleNextError moves to the next error (step 1) or the previous one
// (step -1), going round at the ends of the document.
func (m Model) handleNextError(step int) (tea.Model, tea.Cmd) {
	m.prepareNavigation(false)
	results := m.GetLineResults()
	total := len(results)
	for i := 1; i <= total; i++ {
		line := ((m.cursorLine+step*i)%total + total) % total
		if results[line].isRootError() {
			m.saveCurrentLineAndMoveTo(line)
			m.cursorCol = 0
			return m, nil
		}
	}
	m.statusMsg = "No errors"
	return m, nil
}

// errorSpan returns the runes of the line that its error is about, or 0, 0 when
// there is nothing to mark: blocked lines are fine as written.
func errorSpan(r LineResult) (start, end int) {
	d := r.Diagnostic
	if d == nil || !r.isRootError() || d.Column < 1 {
		return 0, 0
	}
	runes := []rune(r.Source)
	start = d.Column - 1
	if start >= len(runes) {
		return 0, 0
	}
	end = d.EndColumn - 1
	if end <= start {
		// Only the start is known: mark the word there.
		end = start + 1
		for end < len(runes) && (unicode.IsLetter(runes[end]) || unicode.IsDigit(runes[end]) || runes[end] == '_') {
			end++
		}
	}
	return start, min(end, len(runes))
}

// markErrorSpan renders a source line with the runes from start to end
// underlined in the error color.
func markErrorSpan(text string, start, end int, fg, bg color.Color) string {
	runes := []rune(text)
	start, end = min(start, len(runes)), min(end, len(runes))
	plain := lipgloss.NewStyle().Foreground(fg).Background(bg)
	marked := plain.Foreground(theme.CalcErrorFg).Underline(true)
	return plain.Render(string(runes[:start])) + marked.Render(string(runes[start:end])) + plain.Render(string(runes[end:]))
}
