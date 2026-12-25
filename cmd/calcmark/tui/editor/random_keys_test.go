package editor

import (
	"fmt"
	"math/rand/v2"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// Whatever is pressed and clicked, the editor keeps drawing, and undoing it all
// gives the document back, and redoing it all gives the edited one.
func TestAnyKeysThenUndoGivesTheDocumentBack(t *testing.T) {
	const doc = "---\nglobals:\n  tax: 0.2\n---\n" + tripBudget + "Some words that go on for long enough to wrap in the pane, about nights.\n"
	ctrl := func(c rune) tea.Msg { return tea.KeyPressMsg{Code: c, Mod: tea.ModCtrl} }
	plain := func(c rune) tea.Msg { return tea.KeyPressMsg{Code: c} }
	keys := []tea.Msg{
		plain(tea.KeyUp), plain(tea.KeyDown), plain(tea.KeyLeft), plain(tea.KeyRight), plain(tea.KeyEnter),
		plain(tea.KeyEscape), plain(tea.KeyBackspace), plain(tea.KeyDelete), plain(tea.KeyF12), plain(tea.KeyF8),
		ctrl('k'), ctrl('w'), ctrl('g'), ctrl('f'), ctrl('l'), ctrl('u'), ctrl('r'), ctrl(']'), ctrl('z'), ctrl('y'), ctrl(tea.KeyUp), ctrl(tea.KeyDown),
		tea.KeyPressMsg{Code: tea.KeyRight, Mod: tea.ModShift}, tea.KeyPressMsg{Code: tea.KeyDown, Mod: tea.ModShift},
		tea.PasteMsg{Content: "7"}, tea.PasteMsg{Content: "a = 7\nb = 8\nc"},
	}
	for _, c := range "n4 " {
		keys = append(keys, tea.KeyPressMsg{Code: c, Text: string(c)})
	}
	for seed := range uint64(60) {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			t.Parallel()
			rnd := rand.New(rand.NewPCG(seed, 1))
			s := openTerminal(t, doc, 80, 24)
			for range 60 {
				x, y := rnd.IntN(80), rnd.IntN(24)
				switch n := rnd.IntN(len(keys) + 4); {
				case n < len(keys):
					s.send(keys[n])
				case n == len(keys):
					s.click(x, y, 0)
				case n == len(keys)+1:
					s.drag(x, y, rnd.IntN(80), rnd.IntN(24))
				case n == len(keys)+2:
					s.send(evalDebounceMsg{editBufSnapshot: s.m.(Model).editBuf})
				default:
					s.pause()
				}
				if m := s.m.(Model); m.cursorLine < 0 || m.cursorLine >= m.TotalLines() || m.cursorCol < 0 || m.cursorCol > runeLen(textUnderCursor(m)) {
					t.Fatalf("the cursor is at line %d col %d of %d lines", m.cursorLine, m.cursorCol, m.TotalLines())
				}
			}
			_ = s.text()
			s.key(tea.KeyEscape, tea.KeyEscape)
			for range 80 {
				s.ctrl('y')
			}
			edited := s.source()
			for range 80 {
				s.ctrl('z')
			}
			if got := s.source(); got != doc {
				t.Errorf("after undoing everything:\n%s", got)
			}
			for range 80 {
				s.ctrl('y')
			}
			if got := s.source(); got != edited {
				t.Errorf("after redoing everything:\n%s\nwant:\n%s", got, edited)
			}
		})
	}
}

// textUnderCursor is the line being edited, or the document's line.
func textUnderCursor(m Model) string {
	if m.editBufLoaded {
		return m.editBuf
	}
	if lines := m.GetLines(); m.cursorLine < len(lines) {
		return lines[m.cursorLine]
	}
	return ""
}

func TestUndoBringsBackTheText(t *testing.T) {
	const doc = "a = 1\nb = 2\nc = 3\n"
	for name, c := range map[string]struct {
		do     tea.Msg
		edited string
	}{
		"pasting lines":     {tea.PasteMsg{Content: "x = 7\ny = 8\n"}, "x = 7\ny = 8\na = 1\nb = 2\nc = 3\n"},
		"deleting the line": {tea.KeyPressMsg{Code: 'k', Mod: tea.ModCtrl}, "b = 2\nc = 3\n"},
	} {
		t.Run(name, func(t *testing.T) {
			s := openTerminal(t, doc, 80, 24)
			s.send(c.do)
			if got := s.source(); got != c.edited {
				t.Fatalf("edited to:\n%s", got)
			}
			s.ctrl('z')
			if got := s.source(); got != doc {
				t.Errorf("undone to:\n%s", got)
			}
			s.ctrl('y')
			if got := s.source(); got != c.edited {
				t.Errorf("redone to:\n%s", got)
			}
		})
	}
}

// Deleting from inside the frontmatter to a line far below it leaves the
// frontmatter without its end. The text left is what wasn't selected.
func TestDeletingAcrossTheEndOfTheFrontmatter(t *testing.T) {
	const doc = "---\nglobals:\n  tax: 0.2\n---\na = 1\nb = 2\nc = 3\nd = 4\ne = 5\n"
	s := openTerminal(t, doc, 80, 24)
	s.at(1, 0)
	for range 6 {
		s.send(tea.KeyPressMsg{Code: tea.KeyDown, Mod: tea.ModShift})
	}
	s.key(tea.KeyBackspace)
	if got, want := s.source(), "---\nd = 4\ne = 5\n"; got != want {
		t.Errorf("left:\n%s\nwant:\n%s", got, want)
	}
	s.ctrl('z')
	if got := s.source(); got != doc {
		t.Errorf("undone to:\n%s", got)
	}
}

// What is typed right after moving to another line counts as unsaved at once.
func TestTypingAfterMovingIsUnsaved(t *testing.T) {
	s, _ := openOnDisk(t, "a = 1\nb = 2\n")
	s.input("x")
	s.key(tea.KeyDown)
	s.send(ctrlS)
	s.input("y")
	s.ctrl('q')
	s.wants("the question before quitting", "Unsaved changes")
}

// Dividing 10 kg by 0 made the engine panic, which is what a pause halfway
// through typing 0.5 calculates.
func TestACrashInACalculationKeepsTheEditor(t *testing.T) {
	s := openTerminal(t, "\n", 80, 24)
	s.typeText("each = 10 kg / 0")
	s.typeText(".5")
	s.pause()
	s.wants("the text and its result", "each = 10 kg / 0.5", "20 kg")
}
