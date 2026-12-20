package editor

import (
	"os"
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/CalcMark/go-calcmark/v2/spec/document"
)

// A .md file is always embedded: only its cm fences are calc, with or
// without calcmark.mode in its frontmatter. The TUI keeps that through
// every re-parse and saves the file under its own name.

const markdownNotes = "# Notes\n\nrent = 40 * 25\n\n```cm\na = 2\n```\n"

func openMarkdown(t *testing.T) Model {
	t.Helper()
	path := filepath.Join(t.TempDir(), "notes.md")
	if err := os.WriteFile(path, []byte(markdownNotes), 0o644); err != nil {
		t.Fatal(err)
	}
	m := New(nil)
	m.openFile(path)
	if m.statusIsErr {
		t.Fatalf("open: %s", m.statusMsg)
	}
	return m
}

func calcBlockCount(doc *document.Document) int {
	n := 0
	for _, node := range doc.GetBlocks() {
		if _, ok := node.Block.(*document.CalcBlock); ok {
			n++
		}
	}
	return n
}

func TestMarkdownFile_OpensEmbedded(t *testing.T) {
	m := openMarkdown(t)
	if m.pinnedVars["rent"] {
		t.Error("rent is prose in a .md file, but it was evaluated")
	}
	if !m.pinnedVars["a"] {
		t.Error("a, inside the fence, should be evaluated")
	}
}

func TestMarkdownFile_StaysEmbeddedAfterReparse(t *testing.T) {
	m := openMarkdown(t)
	m.redetectBlockTypes()
	if got := calcBlockCount(m.doc); got != 1 {
		t.Errorf("calc blocks after re-parse = %d, want 1 (the fence)", got)
	}
}

func TestMarkdownFile_SavesUnderItsOwnName(t *testing.T) {
	m := openMarkdown(t)
	path := m.filepath
	m.saveFile("")
	if m.statusIsErr {
		t.Fatalf("save: %s", m.statusMsg)
	}
	if m.filepath != path {
		t.Errorf("saved to %s, want %s", m.filepath, path)
	}
	if _, err := os.Stat(path + ".cm"); err == nil {
		t.Error("save wrote a .md.cm file")
	}
}

// Ctrl+G wraps the current line (or the selected lines) in a cm fence, so
// a calculation in a markdown file is evaluated. Ctrl+Z puts it back.
func TestMarkdownFile_CtrlGWrapsLineInFence(t *testing.T) {
	m := openMarkdown(t)
	m.width, m.height = 100, 30
	m.cursorLine = 2 // rent = 40 * 25

	next, _ := m.Update(tea.KeyPressMsg{Code: 'g', Mod: tea.ModCtrl})
	m = next.(Model)

	want := "# Notes\n\n```cm\nrent = 40 * 25\n```\n\n```cm\na = 2\n```\n"
	if got := m.getDocumentContent(); got != want {
		t.Fatalf("content:\n%s\nwant:\n%s", got, want)
	}
	if !m.pinnedVars["rent"] {
		t.Error("rent should be evaluated once it is in a fence")
	}
	if m.cursorLine != 3 {
		t.Errorf("cursor line = %d, want 3 (still on rent)", m.cursorLine)
	}

	next, _ = m.Update(tea.KeyPressMsg{Code: 'z', Mod: tea.ModCtrl})
	m = next.(Model)
	if got := m.getDocumentContent(); got != markdownNotes {
		t.Errorf("after undo:\n%s\nwant:\n%s", got, markdownNotes)
	}
}
