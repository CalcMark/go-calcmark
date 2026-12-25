package editor

// undo_operations.go — Undo/redo operation application on the Model.
// The UndoManager type and EditOperation types are defined in undo.go.

import (
	"iter"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/CalcMark/go-calcmark/v2/spec/document"
)

// handleUndo handles Ctrl+Z - undo last edit batch.
func (m Model) handleUndo() (tea.Model, tea.Cmd) {
	// Clear any active selection — undo changes document content, so stale
	// anchors would reference invalid positions and cause visual artifacts.
	m.ClearSelection()

	// Flush pending edits to document (CRITICAL - Pitfall 4)
	m.transitionToProcessing()

	// Commit any pending batch before undoing
	m.undoBoundary()

	// Get batch to undo
	batch, ok := m.undoManager.Undo()
	if !ok {
		m.statusMsg = "Nothing to undo"
		return m, nil
	}

	m.applyChanges(slices.Backward(batch.Operations), func(op EditOperation) (string, string) { return op.NewText, op.OldText })

	// Restore cursor from first operation (chronologically first - has pre-batch state)
	if len(batch.Operations) > 0 {
		op := batch.Operations[0]
		m.cursorLine = op.CursorLine
		m.cursorCol = op.CursorCol
		m.scrollOffset = op.ScrollOffset

		// Clamp cursor to valid range after undo
		totalLines := m.TotalLines()
		if m.cursorLine >= totalLines {
			m.cursorLine = totalLines - 1
		}
		if m.cursorLine < 0 {
			m.cursorLine = 0
		}
		lines := m.GetLines()
		if m.cursorLine < len(lines) {
			lineLen := runeLen(lines[m.cursorLine])
			if m.cursorCol > lineLen {
				m.cursorCol = lineLen
			}
		}
		if m.cursorCol < 0 {
			m.cursorCol = 0
		}
	}

	// The buffer is for the line the cursor is on now.
	m.editBufLoaded = false
	m.loadCurrentLineIntoEditBuffer()

	m.statusMsg = "Undo"
	m.modified = true
	return m, nil
}

// handleRedo handles Ctrl+Y - redo last undone edit batch.
func (m Model) handleRedo() (tea.Model, tea.Cmd) {
	// Clear any active selection — redo changes document content, so stale
	// anchors would reference invalid positions and cause visual artifacts.
	m.ClearSelection()

	// Flush pending edits to document (CRITICAL - Pitfall 4)
	m.transitionToProcessing()

	// Commit any pending batch before redoing
	m.undoBoundary()

	// Get batch to redo
	batch, ok := m.undoManager.Redo()
	if !ok {
		m.statusMsg = "Nothing to redo"
		return m, nil
	}

	m.applyChanges(slices.All(batch.Operations), func(op EditOperation) (string, string) { return op.OldText, op.NewText })

	// Restore cursor to end state (last operation's position after edit)
	if len(batch.Operations) > 0 {
		lastOp := batch.Operations[len(batch.Operations)-1]
		m.cursorLine, m.cursorCol = endOfText(lastOp.Line, lastOp.Col, lastOp.NewText)
		// Clamp cursorLine to valid range
		totalLines := m.TotalLines()
		if m.cursorLine >= totalLines {
			m.cursorLine = totalLines - 1
		}
		if m.cursorLine < 0 {
			m.cursorLine = 0
		}
		// Clamp cursorCol to valid range
		lines := m.GetLines()
		if m.cursorLine < len(lines) {
			lineLen := runeLen(lines[m.cursorLine])
			if m.cursorCol > lineLen {
				m.cursorCol = lineLen
			}
		}
		if m.cursorCol < 0 {
			m.cursorCol = 0
		}
	}

	// The buffer is for the line the cursor is on now.
	m.editBufLoaded = false
	m.loadCurrentLineIntoEditBuffer()

	m.statusMsg = "Redo"
	m.modified = true
	return m, nil
}

// undoBoundary ends the current undo step, if anything was edited since the last
// one. The step is what changed in the text, whatever the edits were.
func (m *Model) undoBoundary() {
	if m.undoManager.CurrentBatchSize() > 0 {
		m.undoManager.CommitText(m.liveContent())
	}
}

// liveContent is the document's text with the line being typed.
func (m *Model) liveContent() string {
	lines := m.GetLines()
	if m.editBufLoaded && m.cursorLine < len(lines) {
		lines[m.cursorLine] = m.editBuf
	}
	if len(lines) == 0 {
		return ""
	}
	return strings.Join(lines, "\n") + "\n"
}

// applyChanges makes each operation's change to the text, then calculates the
// document. change gives the text to take out and the text to put in.
func (m *Model) applyChanges(ops iter.Seq2[int, EditOperation], change func(EditOperation) (from, to string)) {
	content := m.undoManager.text
	for _, op := range ops {
		from, to := change(op)
		at := textOffset(content, op.Line, op.Col)
		if rest, ok := strings.CutPrefix(content[at:], from); ok {
			content = content[:at] + to + rest
		}
	}
	m.setContent(content)
	m.undoManager.text = content
}

// setContent makes content the document. It always takes the text: when the
// frontmatter can't be read, the settings from before stay in force.
func (m *Model) setContent(content string) {
	m.editBuf = ""
	m.editBufLoaded = false
	m.changedBlockIDs = make(map[string]bool)

	doc, err := m.parse(content)
	m.frontmatterErr = err
	if err != nil {
		if doc = m.parseBody(content); doc == nil {
			return
		}
	}
	m.doc = doc
	m.fullReEvaluate()
}

// parseBody reads content whose frontmatter is broken: the lines up to its
// closing "---", or as many as it had before, are kept as they are.
func (m *Model) parseBody(content string) *document.Document {
	lines := strings.Split(strings.TrimSuffix(content, "\n"), "\n")
	closing := slices.IndexFunc(lines[1:], func(l string) bool { return strings.TrimSpace(l) == "---" })
	head := closing + 2
	if closing < 0 {
		head = min(m.frontmatterLineCount(), len(lines)-1)
	}
	// Frontmatter can't end in an empty line, and the body can't start with "---".
	for head > 1 && lines[head-1] == "" {
		head--
	}
	head = max(head, 1)
	for head < len(lines) && strings.TrimSpace(lines[head]) == "---" {
		head++
	}

	doc, err := m.parse(strings.Join(lines[head:], "\n") + "\n")
	if err != nil {
		return nil
	}
	kept := document.Frontmatter{}
	if fm := m.doc.GetFrontmatter(); fm != nil {
		kept = *fm
	}
	kept.SetRawSource(strings.Join(lines[:head], "\n") + "\n")
	doc.SetFrontmatter(&kept)
	return doc
}
