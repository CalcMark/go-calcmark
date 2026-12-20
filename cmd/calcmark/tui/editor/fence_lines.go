package editor

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/CalcMark/go-calcmark/v2/spec/document"
)

// lineKind is how a source line is tinted in the source pane.
type lineKind int

const (
	lineText  lineKind = iota // markdown prose
	lineCalc                  // a line of a calc block
	lineFence                 // the ```cm or ``` around a calc fence
)

// fenceDelimiterLines returns the 0-based document lines (frontmatter
// included) that open or close a cm fence. Complexity: O(lines).
func fenceDelimiterLines(doc *document.Document) map[int]bool {
	out := map[int]bool{}
	if doc == nil {
		return out
	}
	line := 0
	if fm := doc.GetFrontmatter(); fm != nil {
		line = fm.LineCount()
	}
	for _, node := range doc.GetBlocks() {
		if tb, ok := node.Block.(*document.TextBlock); ok && tb.IsFenceDelimiter() {
			out[line] = true
		}
		line += len(node.Block.Source())
	}
	return out
}

// kind is the tint kind of a source-pane line, given the document's fence
// delimiter lines.
func (sl sourceLine) kind(fences map[int]bool) lineKind {
	switch {
	case sl.isCalc:
		return lineCalc
	case fences[sl.sourceLineIdx]:
		return lineFence
	default:
		return lineText
	}
}

// fencedLines returns the 0-based document lines that belong to a cm
// fence: its delimiters and the calc lines between them.
func fencedLines(doc *document.Document) map[int]bool {
	out := map[int]bool{}
	if doc == nil {
		return out
	}
	line := 0
	if fm := doc.GetFrontmatter(); fm != nil {
		line = fm.LineCount()
	}
	for _, node := range doc.GetBlocks() {
		fenced := false
		switch b := node.Block.(type) {
		case *document.TextBlock:
			fenced = b.IsFenceDelimiter()
		case *document.CalcBlock:
			fenced = b.IsFenced()
		}
		for range node.Block.Source() {
			if fenced {
				out[line] = true
			}
			line++
		}
	}
	return out
}

// fenceWrapRefusal says why lines start..end (0-based, inclusive) can't be
// wrapped in a cm fence, or returns "" when they can.
func fenceWrapRefusal(doc *document.Document, start, end int) string {
	if fm := doc.GetFrontmatter(); fm != nil && start < fm.LineCount() {
		return "Frontmatter can't go in a cm fence"
	}
	fenced := fencedLines(doc)
	for line := start; line <= end; line++ {
		if fenced[line] {
			return "Already in a cm fence"
		}
	}
	return ""
}

// wrapInFence returns a copy of lines with lines[start..end] (inclusive)
// between a ```cm opener and a ``` closer.
func wrapInFence(lines []string, start, end int) []string {
	out := make([]string, 0, len(lines)+2)
	out = append(out, lines[:start]...)
	out = append(out, "```cm")
	out = append(out, lines[start:end+1]...)
	out = append(out, "```")
	return append(out, lines[end+1:]...)
}

// handleWrapInFence wraps the current line, or the selected lines, in a
// cm fence so they are evaluated in an embedded (markdown) document. The
// whole change is one undo step.
func (m Model) handleWrapInFence() (tea.Model, tea.Cmd) {
	m.transitionToProcessing()
	m.undoManager.ForceBoundary()

	start, end := m.cursorLine, m.cursorLine
	if m.HasSelection() {
		var endCol int
		start, _, end, endCol = m.GetSelectionRange()
		if endCol == 0 && end > start {
			end-- // a selection ending at a line start doesn't take that line
		}
	}
	if reason := fenceWrapRefusal(m.doc, start, end); reason != "" {
		m.statusMsg = reason
		m.statusIsErr = true
		return m, nil
	}

	oldContent := m.getDocumentContent()
	beforeLine, beforeCol, beforeScroll := m.cursorLine, m.cursorCol, m.scrollOffset
	lines := strings.Split(strings.TrimSuffix(oldContent, "\n"), "\n")
	content := strings.Join(wrapInFence(lines, start, end), "\n") + "\n"

	newDoc, err := m.parse(content)
	if err != nil {
		m.statusMsg = fmt.Sprintf("Wrap failed: %v", err)
		m.statusIsErr = true
		return m, nil
	}
	m.doc = newDoc
	m.frontmatterErr = nil
	m.fullReEvaluate()
	m.autoPinVariables()
	m.ClearSelection()
	m.cursorLine++ // the opener pushed the line down
	m.editBuf = ""
	m.editBufLoaded = false
	m.modified = true

	cmd := m.recordEdit(EditOperation{
		Type:         OpDocReplace,
		OldText:      oldContent,
		NewText:      content,
		CursorLine:   beforeLine,
		CursorCol:    beforeCol,
		ScrollOffset: beforeScroll,
	})
	m.undoManager.ForceBoundary()
	m.statusMsg = "Wrapped in a cm fence"
	return m, cmd
}
