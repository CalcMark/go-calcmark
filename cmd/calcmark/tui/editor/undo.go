// Package editor provides the TUI editor for CalcMark documents.
package editor

import (
	"strings"
	"time"
	"unicode/utf8"
)

// undoGroupingDelay is the duration of typing pause that creates an undo boundary.
// Consecutive typing within this duration groups into a single undo step.
// Per CONTEXT.md: 1-2 seconds, starting with 1 second.
const undoGroupingDelay = 1000 * time.Millisecond

// maxUndoText is how many bytes of document text the undo history may hold.
// Some edits store the whole document before and after, so the number of steps
// alone doesn't bound the memory.
const maxUndoText = 64 << 20

// undoGroupMsg is sent when the grouping timer fires to commit the current batch.
// The batchID field prevents stale timer commits using the same pattern as evalDebounceMsg.
// If batchID doesn't match the manager's current groupID, the timer is stale and ignored.
type undoGroupMsg struct {
	batchID int
}

// OpType represents the type of edit operation.
type OpType int

const (
	// OpInsert represents an insertion of text within a line.
	OpInsert OpType = iota
	// OpDelete represents a deletion of text within a line.
	OpDelete
	// OpReplace represents a replacement of text (delete + insert at same position).
	OpReplace
	// OpInsertLine represents insertion of a new line (Enter key).
	// Line field is the line number where the split occurred.
	// OldText is the original full line content.
	// NewText is not used.
	// The new line is inserted at Line+1.
	OpInsertLine
	// OpDeleteLine represents deletion of a line (Backspace at BOL, Delete at EOL).
	// Line field is the line number that was deleted.
	// OldText is the deleted line's content.
	// NewText is not used.
	OpDeleteLine
	// OpDocReplace represents an atomic whole-document replacement.
	// Used for operations that rebuild the document (e.g., frontmatter insertion/removal).
	// OldText is the full document content before the operation.
	// NewText is the full document content after the operation.
	// Line and Col are not used.
	OpDocReplace
)

// String returns the string representation of OpType.
func (t OpType) String() string {
	switch t {
	case OpInsert:
		return "Insert"
	case OpDelete:
		return "Delete"
	case OpReplace:
		return "Replace"
	case OpInsertLine:
		return "InsertLine"
	case OpDeleteLine:
		return "DeleteLine"
	case OpDocReplace:
		return "DocReplace"
	default:
		return "Unknown"
	}
}

// EditOperation captures a single edit operation with position and text.
// Each operation stores enough information to both undo and redo.
//
// Memory estimate: ~100 bytes base + len(OldText) + len(NewText)
type EditOperation struct {
	// Type is the kind of operation (insert, delete, replace).
	Type OpType

	// Line and Col specify where the edit occurred (0-indexed).
	Line int
	Col  int

	// OldText is the text that was removed (empty for insert).
	OldText string

	// NewText is the text that was added (empty for delete).
	NewText string

	// CursorLine and CursorCol store the cursor position BEFORE the operation.
	// This allows undo to restore the exact cursor state.
	CursorLine int
	CursorCol  int

	// ScrollOffset stores the scroll position BEFORE the operation.
	// This allows undo to restore the viewport state.
	ScrollOffset int
}

// UndoBatch groups multiple operations that should be undone together.
// This enables natural undo boundaries (e.g., typing until pause becomes one undo).
type UndoBatch struct {
	// Operations is the list of operations in this batch, in execution order.
	Operations []EditOperation

	// Timestamp records when this batch was finalized.
	// Used for timer-based grouping decisions.
	Timestamp time.Time
}

// textBytes returns how much document text the batch holds.
func (b UndoBatch) textBytes() int {
	n := 0
	for _, op := range b.Operations {
		n += len(op.OldText) + len(op.NewText)
	}
	return n
}

// UndoManager manages the undo/redo history using a circular buffer.
// It stores operation batches rather than full document snapshots for memory efficiency.
//
// Design decisions (from CONTEXT.md):
// - Memory-only storage (no swap files)
// - Soft limit of 1000 states
// - Oldest states dropped silently when full
// - Fresh history on file open
// - Oldest states dropped once their text passes maxUndoText
//
// Grouping behavior (from CONTEXT.md):
// - Timer expiry (1 second pause) -> auto boundary
// - Enter key -> immediate boundary (always creates boundary)
// - Arrow keys -> immediate boundary (navigation creates boundary)
// - Line joins (Delete at EOL, Backspace at BOL) -> immediate boundary (separate step)
// - Paste -> immediate boundary before AND after (one step)
// - Scroll -> NO boundary (scroll doesn't create boundary)
// - Character typing: No boundary (grouped by timer)
// - Delete/Backspace within line: No boundary (grouped by timer)
type UndoManager struct {
	// history is a circular buffer of committed batches.
	// Pre-allocated to maxHistory capacity.
	history []UndoBatch

	// head points to the next write position in the circular buffer.
	head int

	// size tracks how many batches are currently in history.
	size int

	// redoStack holds batches that were undone and can be redone.
	// Cleared when new edits are made (standard undo/redo behavior).
	redoStack []UndoBatch

	// text is the document when the last batch was committed or undone.
	text string

	// current holds uncommitted operations for the current batch.
	current []EditOperation

	// maxHistory is the maximum number of batches to keep.
	maxHistory int

	// textBytes is the document text held by the batches in history.
	textBytes int

	// groupID is incremented on each AddOperation to invalidate pending timers.
	// When a timer fires, if its batchID doesn't match groupID, the timer is stale.
	// This is the same pattern used by evalDebounceMsg.editBufSnapshot.
	groupID int
}

// NewUndoManager creates a new UndoManager with the specified history limit.
// The history slice is pre-allocated to avoid allocations during editing.
func NewUndoManager(maxHistory int) *UndoManager {
	if maxHistory < 1 {
		maxHistory = 1
	}
	return &UndoManager{
		history:    make([]UndoBatch, maxHistory),
		maxHistory: maxHistory,
		redoStack:  make([]UndoBatch, 0),
		current:    make([]EditOperation, 0),
	}
}

// AddOperation adds an operation to the current uncommitted batch.
// This clears the redo stack (standard undo/redo behavior per CONTEXT.md discretion).
// The groupID is incremented to invalidate any pending grouping timers.
func (m *UndoManager) AddOperation(op EditOperation) {
	m.current = append(m.current, op)
	// Clear redo stack on new edit (standard behavior) and zero backing array.
	clear(m.redoStack)
	m.redoStack = m.redoStack[:0]
	// Increment groupID to invalidate stale timers
	m.groupID++
}

// push adds a batch to history, dropping the oldest ones while there are too
// many or they hold too much text. The newest batch always stays.
func (m *UndoManager) push(batch UndoBatch) {
	m.textBytes += batch.textBytes()
	for m.size == m.maxHistory || (m.size > 0 && m.textBytes > maxUndoText) {
		oldest := (m.head - m.size + m.maxHistory) % m.maxHistory
		m.textBytes -= m.history[oldest].textBytes()
		m.history[oldest] = UndoBatch{}
		m.size--
	}
	m.history[m.head] = batch
	m.head = (m.head + 1) % m.maxHistory
	m.size++
}

// GetGroupID returns the current groupID for timer validation.
// Timer messages compare their batchID against this value to detect staleness.
func (m *UndoManager) GetGroupID() int {
	return m.groupID
}

// CommitBatch finalizes the current operations as a batch in history.
// If there are no current operations, this is a no-op.
// The batch is timestamped with the current time.
func (m *UndoManager) CommitBatch() {
	if len(m.current) == 0 {
		return
	}

	batch := UndoBatch{
		Operations: m.current,
		Timestamp:  time.Now(),
	}

	m.push(batch)

	// Reset current batch
	m.current = make([]EditOperation, 0)
}

// CommitText commits what changed since the last batch, now that the document
// reads now, as one operation. The current operations say where the cursor was
// and where the editing began. Edits that cancel out leave no batch.
func (m *UndoManager) CommitText(now string) {
	if len(m.current) == 0 {
		return
	}
	first := m.current[0]
	line, col := first.Line, first.Col
	for _, op := range m.current[1:] {
		if op.Line < line || op.Line == line && op.Col < col {
			line, col = op.Line, op.Col
		}
	}
	change := changedText(m.text, now, textOffset(m.text, line, col))
	change.CursorLine, change.CursorCol, change.ScrollOffset = first.CursorLine, first.CursorCol, first.ScrollOffset
	m.text = now
	m.current = m.current[:0]
	if change.OldText != change.NewText {
		m.current = append(m.current, change)
	}
	m.CommitBatch()
}

// changedText returns the smallest change that turns before into after. It
// begins no later than the byte start, which tells apart two readings of the
// same change, such as which of two equal letters was typed.
func changedText(before, after string, start int) EditOperation {
	head := 0
	for head < min(len(before), len(after), start) && before[head] == after[head] {
		head++
	}
	for head > 0 && !(utf8.RuneStart(at(before, head)) && utf8.RuneStart(at(after, head))) {
		head--
	}
	tail := 0
	for tail < min(len(before), len(after))-head && before[len(before)-1-tail] == after[len(after)-1-tail] {
		tail++
	}
	for tail > 0 && !utf8.RuneStart(before[len(before)-tail]) {
		tail--
	}
	line := strings.Count(before[:head], "\n")
	return EditOperation{
		Type:    OpReplace,
		Line:    line,
		Col:     utf8.RuneCountInString(before[strings.LastIndexByte(before[:head], '\n')+1 : head]),
		OldText: strings.Clone(before[head : len(before)-tail]),
		NewText: strings.Clone(after[head : len(after)-tail]),
	}
}

// at is the byte of s at i, or a newline past its end.
func at(s string, i int) byte {
	if i < len(s) {
		return s[i]
	}
	return '\n'
}

// textOffset is the byte of text at a 0-based line and rune column, or the
// nearest one before it that exists.
func textOffset(text string, line, col int) int {
	offset := 0
	for ; line > 0; line-- {
		i := strings.IndexByte(text[offset:], '\n')
		if i < 0 {
			return len(text)
		}
		offset += i + 1
	}
	for ; col > 0 && offset < len(text) && text[offset] != '\n'; col-- {
		_, size := utf8.DecodeRuneInString(text[offset:])
		offset += size
	}
	return offset
}

// endOfText is where text ends when it starts at line and col.
func endOfText(line, col int, text string) (endLine, endCol int) {
	if i := strings.LastIndexByte(text, '\n'); i >= 0 {
		return line + strings.Count(text, "\n"), utf8.RuneCountInString(text[i+1:])
	}
	return line, col + utf8.RuneCountInString(text)
}

// Undo pops the most recent batch from history for reversal.
// Returns the batch and true if successful, or an empty batch and false if history is empty.
// The undone batch is pushed to the redo stack.
func (m *UndoManager) Undo() (UndoBatch, bool) {
	if m.size == 0 {
		return UndoBatch{}, false
	}

	// Pop from circular buffer (head-1, wrapping) and zero the vacated slot.
	m.head = (m.head - 1 + m.maxHistory) % m.maxHistory
	m.size--

	batch := m.history[m.head]
	m.history[m.head] = UndoBatch{}
	m.textBytes -= batch.textBytes()

	// Push to redo stack
	m.redoStack = append(m.redoStack, batch)

	return batch, true
}

// Redo pops the most recent undone batch from the redo stack.
// Returns the batch and true if successful, or an empty batch and false if redo stack is empty.
// The redone batch is pushed back to history.
func (m *UndoManager) Redo() (UndoBatch, bool) {
	if len(m.redoStack) == 0 {
		return UndoBatch{}, false
	}

	// Pop from redo stack and zero the vacated slot.
	lastIdx := len(m.redoStack) - 1
	batch := m.redoStack[lastIdx]
	m.redoStack[lastIdx] = UndoBatch{}
	m.redoStack = m.redoStack[:lastIdx]

	m.push(batch)

	return batch, true
}

// HasUndo returns true if there are batches available to undo.
func (m *UndoManager) HasUndo() bool {
	return m.size > 0
}

// HasRedo returns true if there are batches available to redo.
func (m *UndoManager) HasRedo() bool {
	return len(m.redoStack) > 0
}

// Clear resets all undo/redo state and zeroes backing slices so old document
// strings can be garbage collected.
// Called when opening a new file (per CONTEXT.md: fresh start).
func (m *UndoManager) Clear() {
	clear(m.history)
	clear(m.redoStack)
	clear(m.current)
	m.head = 0
	m.size = 0
	m.textBytes = 0
	m.redoStack = m.redoStack[:0]
	m.current = m.current[:0]
}

// CurrentBatchSize returns the number of uncommitted operations.
// Useful for deciding when to commit based on operation count.
func (m *UndoManager) CurrentBatchSize() int {
	return len(m.current)
}

// HistorySize returns the number of committed batches in history.
func (m *UndoManager) HistorySize() int {
	return m.size
}

// CommitCurrentBatch commits the current uncommitted operations as a batch immediately.
// This is used when the grouping timer fires after a typing pause.
// If there are no current operations, this is a no-op.
//
// This is an alias for CommitBatch with semantic clarity for timer-based usage.
// The groupID is NOT reset, so any pending timers remain invalidated.
func (m *UndoManager) CommitCurrentBatch() {
	m.CommitBatch()
}

// ForceBoundary creates an immediate undo boundary by committing the current batch.
// This is used for operations that should always create a boundary:
//   - Enter key (new line)
//   - Arrow keys (navigation)
//   - Line joins (Delete at EOL, Backspace at BOL)
//   - Before and after paste operations
//
// Unlike timer-based commits, this is called synchronously when the boundary-creating
// action occurs. The effect is identical to CommitCurrentBatch, but the name makes
// the intent clear in calling code.
func (m *UndoManager) ForceBoundary() {
	m.CommitBatch()
}
