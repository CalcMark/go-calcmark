package editor

import (
	"fmt"
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"
)

// jumpState remembers the last jump to a definition, so the same key goes back.
type jumpState struct {
	from, to position
	made     bool
}

// handleGoToDefinition goes to the line that defines the name at the cursor, or
// back to where the last such jump began.
func (m Model) handleGoToDefinition() (tea.Model, tea.Cmd) {
	m.prepareNavigation(false)
	here := position{m.cursorLine, m.cursorCol}
	if m.jump.made && here == m.jump.to {
		m.moveTo(m.jump.from.line, m.jump.from.col)
		m.jump = jumpState{}
		return m, nil
	}

	runes := []rune(m.editBuf)
	start, end := nameAt(runes, m.cursorCol)
	if start == end || unicode.IsDigit(runes[start]) {
		m.statusMsg = "No name here"
		return m, nil
	}
	name := string(runes[start:end])
	// @globals.tax and @tax read the frontmatter, whatever the document defines.
	global := start > 0 && (runes[start-1] == '@' || runes[start-1] == '.')

	to, ok := m.definitionOf(name, global)
	switch {
	case !ok:
		m.statusMsg = fmt.Sprintf("%q isn't defined in this document", name)
		return m, nil
	case to.line == here.line:
		m.statusMsg = name + " is defined here"
		return m, nil
	}
	m.jump = jumpState{from: here, to: to, made: true}
	m.moveTo(to.line, to.col)
	m.statusMsg = fmt.Sprintf("Defined here. The same key goes back to line %d", here.line+1)
	return m, nil
}

// definitionOf finds the line that gives name its value for the cursor line: the
// nearest above it, else the cursor line itself, else the first below, else the
// frontmatter.
func (m *Model) definitionOf(name string, global bool) (position, bool) {
	lines := m.GetLines()
	frontmatter := m.frontmatterLineCount()
	at := func(i int) position {
		return position{i, runeLen(lines[i]) - runeLen(strings.TrimLeft(lines[i], " \t"))}
	}
	if !global {
		found := -1
		for i, r := range m.GetLineResults() {
			if i > m.cursorLine && found >= 0 {
				break
			}
			if r.IsCalc && definesName(lines[i], name, '=') && (i != m.cursorLine || found < 0) {
				found = i
			}
		}
		if found >= 0 {
			return at(found), true
		}
	}
	for i := range min(frontmatter, len(lines)) {
		if definesName(lines[i], name, ':') {
			return at(i), true
		}
	}
	return position{}, false
}

// definesName reports whether line gives name a value: `name =` in a
// calculation, `name:` in the frontmatter.
func definesName(line, name string, sign byte) bool {
	rest, ok := strings.CutPrefix(strings.TrimSpace(line), name)
	rest = strings.TrimLeft(rest, " \t")
	return ok && rest != "" && rest[0] == sign && !strings.HasPrefix(rest, "==")
}
