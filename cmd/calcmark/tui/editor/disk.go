package editor

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/CalcMark/go-calcmark/v2/cmd/calcmark/docfile"
	"github.com/CalcMark/go-calcmark/v2/cmd/calcmark/filecheck"
)

// disk.go keeps the document and its file together: it notices when another
// program changes the file, and keeps a recovery copy of unsaved text.

// diskInterval is how often the file is looked at and the recovery copy written.
const diskInterval = time.Second

// diskState is what the editor knows about the open document's file.
type diskState struct {
	known   bool        // False until the file was read or written here
	content string      // What it held then
	info    os.FileInfo // Its size and time then, to skip reading it again
	pending string      // An outside change the user was told about, "" if none
}

// diskTickMsg asks for the next look at the file.
type diskTickMsg struct{}

// diskReportMsg is what a look at the file found.
type diskReportMsg struct {
	path    string
	changed bool // content and info are set only when the file changed
	content string
	info    os.FileInfo
	keepErr error // Why the recovery copy couldn't be written
}

// WatchDisk starts looking at the file at a steady pace.
func (m Model) WatchDisk() tea.Cmd { return nextDiskTick() }

func nextDiskTick() tea.Cmd {
	return tea.Tick(diskInterval, func(time.Time) tea.Msg { return diskTickMsg{} })
}

// absPath is the full path of the open document, "" if it has none.
func (m *Model) absPath() string {
	if m.filepath == "" {
		return ""
	}
	path, err := filepath.Abs(m.filepath)
	if err != nil {
		return m.filepath
	}
	return path
}

// noteDisk remembers that the document's file holds content.
func (m *Model) noteDisk(content string) {
	info, _ := os.Stat(m.absPath())
	m.disk = diskState{known: true, content: content, info: info}
}

// unsavedText is the document as it is on screen, letters still being typed
// included.
func (m *Model) unsavedText() string {
	lines := m.GetLines()
	if m.userIsTyping && m.cursorLine < len(lines) {
		lines[m.cursorLine] = m.editBuf
	}
	return strings.Join(lines, "\n") + "\n"
}

// lookAtDisk returns the command for one look: it keeps the recovery copy up to
// date and reads the file if it changed. Both happen outside Update, so a slow
// disk doesn't hold up typing.
func (m *Model) lookAtDisk() tea.Cmd {
	path, disk, recovery := m.absPath(), m.disk, m.recovery
	unsaved, text := m.hasUnsavedChanges(), ""
	if unsaved && recovery != nil {
		text = m.unsavedText()
	}
	return func() tea.Msg {
		report := diskReportMsg{path: path}
		if recovery != nil {
			if unsaved {
				report.keepErr = recovery.Keep(path, text)
			} else {
				recovery.Clear()
			}
		}
		if path == "" || !disk.known {
			return report
		}
		info, err := os.Stat(path)
		if err != nil || sameVersion(info, disk.info) || info.Size() > filecheck.MaxFileSize {
			return report
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return report
		}
		report.changed, report.content, report.info = true, string(data), info
		return report
	}
}

// sameVersion reports whether two looks at a file saw the same one.
func sameVersion(a, b os.FileInfo) bool {
	return a != nil && b != nil && os.SameFile(a, b) && a.Size() == b.Size() && a.ModTime().Equal(b.ModTime())
}

// handleDiskReport takes in an outside change: at once when nothing here is
// unsaved, otherwise by saying so and leaving the choice for the next save.
func (m *Model) handleDiskReport(r diskReportMsg) {
	if r.keepErr != nil && !m.recoveryFailed {
		m.recoveryFailed = true
		m.statusMsg = fmt.Sprintf("Can't keep a recovery copy: %v", r.keepErr)
		m.statusIsErr = true
	}
	if !r.changed || r.path != m.absPath() {
		return
	}
	if r.content == m.disk.content {
		m.disk.info = r.info
		m.disk.pending = ""
		return
	}
	if !m.hasUnsavedChanges() {
		// A dialog stays as it is; the next look comes back to this.
		if m.mode == StateDefault && m.takeFromDisk(r.content) {
			m.disk.info = r.info
			m.statusMsg = fmt.Sprintf("Reloaded: %s changed on disk", filepath.Base(r.path))
		}
		return
	}
	if r.content != m.disk.pending {
		m.disk.pending = r.content
		m.statusMsg = fmt.Sprintf("%s changed on disk. Saving asks which version to keep", filepath.Base(r.path))
		m.statusIsErr = true
	}
}

// takeFromDisk puts the file's content in the editor. It is one edit, so undo
// brings back what was there.
func (m *Model) takeFromDisk(content string) bool {
	fail := func(err error) bool {
		if content != m.disk.pending {
			m.disk.pending = content
			m.statusMsg = fmt.Sprintf("%s changed on disk but can't be read: %v", filepath.Base(m.filepath), err)
			m.statusIsErr = true
		}
		return false
	}
	if err := filecheck.ValidateContent([]byte(content)); err != nil {
		return fail(err)
	}
	doc, err := m.parse(content)
	if err != nil {
		return fail(err)
	}

	m.flushTyping()
	before := EditOperation{
		Type:         OpDocReplace,
		OldText:      m.getDocumentContent(),
		CursorLine:   m.cursorLine,
		CursorCol:    m.cursorCol,
		ScrollOffset: m.scrollOffset,
	}
	m.undoManager.ForceBoundary()
	m.ClearSelection()
	m.typedLine = noTypedLine
	m.doc = doc
	m.frontmatterErr = nil
	m.editBuf = ""
	m.editBufLoaded = false
	m.fullReEvaluate()
	m.transitionToReady()

	before.NewText = m.getDocumentContent()
	_ = m.recordEdit(before) // ForceBoundary closes the batch, so its timer isn't needed
	m.undoManager.ForceBoundary()

	m.loadCurrentLineIntoEditBuffer()
	m.cursorCol = min(m.cursorCol, runeLen(m.editBuf))
	m.adjustScrollForCursor()

	m.modified = false
	m.savedContent = before.NewText
	m.noteDisk(content)
	return true
}

// saveConflict looks at the file about to be written and returns the question
// to ask first, or nil when writing content there loses nothing.
func (m *Model) saveConflict(path, content string) *filePrompt {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) || err != nil || bytes.Equal(data, []byte(content)) {
		return nil // Nothing there, nothing to lose, or an error that writing will report
	}
	if path != m.absPath() {
		return &filePrompt{kind: promptReplace, path: path}
	}
	if !m.disk.known || string(data) == m.disk.content {
		return nil
	}
	return &filePrompt{kind: promptChanged, path: path, theirs: string(data)}
}

// EnableRecovery keeps a copy of unsaved text in dir from now on, and offers
// the copy an earlier editor left there for this document.
func (m *Model) EnableRecovery(dir string) {
	m.recovery = docfile.NewRecovery(dir)
	found, ok := m.recovery.Find(m.absPath())
	if !ok {
		return
	}
	if found.Content == m.getDocumentContent() {
		_ = found.Remove() // It was saved after all
		return
	}
	m.enterFilePrompt(&filePrompt{kind: promptRecover, path: found.Path, found: found})
}

// quit ends the editor. What is unsaved now was given up on purpose.
func (m *Model) quit() tea.Cmd {
	if m.recovery != nil {
		m.recovery.Close()
	}
	m.quitting = true
	return tea.Quit
}
