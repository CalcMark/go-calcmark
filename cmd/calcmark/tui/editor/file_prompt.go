package editor

import (
	"fmt"
	"path/filepath"
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/CalcMark/go-calcmark/v2/cmd/calcmark/config/theme"
	"github.com/CalcMark/go-calcmark/v2/cmd/calcmark/docfile"
)

// file_prompt.go asks which version of a document to keep when there are two.

type filePromptKind int

const (
	promptChanged filePromptKind = iota // The file changed on disk since it was opened
	promptReplace                       // Another file has the chosen name
	promptRecover                       // An earlier editor left unsaved text behind
)

// filePrompt is a question about two versions of a document.
type filePrompt struct {
	kind   filePromptKind
	path   string
	theirs string       // promptChanged: what the file holds now
	found  docfile.Copy // promptRecover: the text left behind
}

// filePromptChoice is one answer: its key and what it does.
type filePromptChoice struct{ key, does string }

func (p filePrompt) choices() []filePromptChoice {
	switch p.kind {
	case promptChanged:
		return []filePromptChoice{{"m", "keep mine and replace the file"}, {"t", "take theirs (undo brings mine back)"}, {"esc", "decide later"}}
	case promptReplace:
		return []filePromptChoice{{"r", "replace it"}, {"esc", "don't save"}}
	default:
		return []filePromptChoice{{"r", "restore it"}, {"d", "throw it away"}, {"esc", "decide later"}}
	}
}

// text returns the question's title and what led to it.
func (p filePrompt) text() (title, detail string) {
	name := filepath.Base(p.path)
	switch p.kind {
	case promptChanged:
		return name + " changed on disk", "Another program changed it after you opened it."
	case promptReplace:
		return name + " already exists", "Saving here replaces what it holds."
	}
	if p.path == "" {
		name = "a new document"
	}
	return "Unsaved text found", fmt.Sprintf("From %s, last edited %s.", name, p.found.SavedAt.Local().Format("Jan 2, 2006 at 15:04"))
}

func (m *Model) enterFilePrompt(p *filePrompt) {
	m.filePrompt = p
	m.mode = StateFilePrompt
	m.statusMsg = ""
	m.statusIsErr = false
}

func (m Model) handleFilePromptKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	p := *m.filePrompt
	switch msg.String() {
	case "esc":
		m.exitOverlay()
		if p.kind != promptRecover {
			m.statusMsg = "Not saved"
		}
		return m, nil

	case "m":
		if p.kind == promptChanged {
			return m.saveAnyway(p.path)
		}

	case "t":
		if p.kind == promptChanged {
			if !m.takeFromDisk(p.theirs) {
				m.exitOverlay()
				return m, nil
			}
			m.statusMsg = fmt.Sprintf("Reloaded: %s", filepath.Base(p.path))
			return m.completePendingSaveAction()
		}

	case "r":
		if p.kind == promptReplace {
			return m.saveAnyway(p.path)
		}
		if p.kind == promptRecover {
			m.restore(p.found)
			return m, nil
		}

	case "d":
		if p.kind == promptRecover {
			_ = p.found.Remove()
			m.exitOverlay()
		}
	}
	return m, nil
}

// saveAnyway writes the document over what the file at path holds, then goes on
// with what the save was for.
func (m Model) saveAnyway(path string) (tea.Model, tea.Cmd) {
	if !m.writeFile(path, m.getDocumentContent()) {
		status := m.statusMsg
		m.exitOverlay()
		m.statusMsg, m.statusIsErr = status, true
		return m, nil
	}
	return m.completePendingSaveAction()
}

// restore puts recovered text in the editor as an unsaved change.
func (m *Model) restore(found docfile.Copy) {
	m.exitOverlay()
	disk, saved := m.disk, m.savedContent
	if !m.takeFromDisk(found.Content) {
		m.statusMsg = "Can't show the unsaved text. It is kept in " + found.File()
		m.statusIsErr = true
		return
	}
	m.disk, m.savedContent, m.modified = disk, saved, true
	m.statusMsg = "Restored unsaved text. Ctrl+S saves it"
	// The found copy goes once this editor has its own.
	if m.recovery.Keep(m.absPath(), found.Content) == nil {
		_ = found.Remove()
	}
}

func (m Model) renderFilePrompt() string {
	const width = 56
	o := NewOverlayStyle(min(width, max(m.width-2, 20)))
	title, detail := m.filePrompt.text()

	lines := []string{o.TopBorder, o.WrapRow(o.PadLine(" "+title, theme.TextBright, o.ItemBg, true)), o.SepRow()}
	wrapped := lipgloss.NewStyle().Width(o.InnerWidth - 2).Render(detail)
	for line := range strings.SplitSeq(wrapped, "\n") {
		lines = append(lines, o.WrapRow(o.PadLine(" "+line, theme.TextMuted, o.ItemBg, false)))
	}
	lines = append(lines, o.WrapRow(o.PadLine("", theme.Text, o.ItemBg, false)))
	for _, c := range m.filePrompt.choices() {
		b := key.NewBinding(key.WithKeys(c.key), key.WithHelp(fmt.Sprintf("%-3s", c.key), c.does))
		lines = append(lines, o.WrapRow(o.PadStyled(o.keyHints([]key.Binding{b}), o.ItemBg)))
	}
	return strings.Join(append(lines, o.BottomBorder), "\n")
}
