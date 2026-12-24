package editor

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/CalcMark/go-calcmark/v2/spec/document"
)

// openEditor returns an editor showing source in a w×h terminal.
func openEditor(t *testing.T, source string, w, h int) Model {
	t.Helper()
	doc, err := document.NewDocument(source)
	if err != nil {
		t.Fatal(err)
	}
	return send(New(doc), tea.WindowSizeMsg{Width: w, Height: h})
}

// send feeds messages to the editor one at a time, as Bubble Tea does.
func send(m Model, msgs ...tea.Msg) Model {
	for _, msg := range msgs {
		next, _ := m.Update(msg)
		m = next.(Model)
	}
	return m
}

// pressRunes presses one key per rune; "\n" is Enter.
func pressRunes(m Model, s string) Model {
	for _, r := range s {
		if r == '\n' {
			m = send(m, tea.KeyPressMsg{Code: tea.KeyEnter})
			continue
		}
		m = send(m, tea.KeyPressMsg{Code: r, Text: string(r)})
	}
	return m
}

func press(code rune) tea.KeyPressMsg { return tea.KeyPressMsg{Code: code} }

// screen returns the rendered frame as plain text rows.
func screen(m Model) []string {
	return strings.Split(stripANSI(m.View().Content), "\n")
}

func numberedLines(n int) string {
	var b strings.Builder
	for i := range n {
		b.WriteString("v" + string(rune('a'+i/26)) + string(rune('a'+i%26)) + " = 1\n")
	}
	return b.String()
}

func TestTypingAfterPageKeysKeepsEveryLine(t *testing.T) {
	source := numberedLines(60)
	want := strings.Split(strings.TrimSuffix(source, "\n"), "\n")

	for name, keys := range map[string][]tea.Msg{
		"page down":            {press(tea.KeyPgDown)},
		"page down and up":     {press(tea.KeyPgDown), press(tea.KeyPgDown), press(tea.KeyPgUp)},
		"shift page down, esc": {tea.KeyPressMsg{Code: tea.KeyPgDown, Mod: tea.ModShift}, press(tea.KeyLeft), press(tea.KeyPgDown)},
	} {
		t.Run(name, func(t *testing.T) {
			m := send(openEditor(t, source, 100, 24), keys...)
			line := m.CursorLine()
			m = send(pressRunes(send(m, press(tea.KeyEnd)), "0"), press(tea.KeyUp))

			expected := slices.Clone(want)
			expected[line] += "0"
			if got := m.GetLines(); !slices.Equal(got, expected) {
				t.Errorf("line %d: got %q, want %q", line, got[line], expected[line])
			}
		})
	}
}

func TestPageKeysShowEveryLine(t *testing.T) {
	m := openEditor(t, numberedLines(60), 100, 24)
	seen := strings.Join(screen(m), "\n")
	for range 5 {
		m = send(m, press(tea.KeyPgDown))
		seen += strings.Join(screen(m), "\n")
	}
	for line := range strings.SplitSeq(strings.TrimSpace(numberedLines(60)), "\n") {
		if !strings.Contains(seen, line) {
			t.Errorf("paging through the document never showed %q", line)
		}
	}
}

func TestMovingTheCursorIsNotAnEdit(t *testing.T) {
	keys := []tea.Msg{
		press(tea.KeyDown), press(tea.KeyUp), press(tea.KeyPgDown), press(tea.KeyPgUp),
		tea.KeyPressMsg{Code: tea.KeyEnd, Mod: tea.ModCtrl},
		tea.MouseWheelMsg{Button: tea.MouseWheelUp},
		tea.KeyPressMsg{Code: tea.KeyDown, Mod: tea.ModShift}, press(tea.KeyLeft),
	}
	m := openEditor(t, numberedLines(60), 100, 24)
	for _, key := range keys {
		m = send(m, key)
		if m.IsModified() {
			t.Fatalf("document is marked as changed after %v", key)
		}
	}
	if m = send(pressRunes(m, "0"), press(tea.KeyDown)); !m.IsModified() {
		t.Error("document is not marked as changed after typing")
	}
}

func TestAutocompleteOffersVariablesTypedInThisSession(t *testing.T) {
	m := pressRunes(openEditor(t, "", 100, 24), "price = 5\ntax = pri")
	var names []string
	for _, s := range m.GetAutocompleteState().Suggestions {
		names = append(names, s.Name)
	}
	if !slices.Contains(names, "price") {
		t.Errorf("suggestions for %q = %q, want price among them", "pri", names)
	}
}

func TestAutocompletePopupSitsNextToWrappedCursorLine(t *testing.T) {
	prose := strings.Repeat("a long line of prose that wraps ", 8)
	m := openEditor(t, prose+"\n\n"+prose+"\n\nprice = 1\n\n", 100, 40)
	for range 5 {
		m = send(m, press(tea.KeyDown))
	}
	rows := screen(pressRunes(m, "x = av"))
	cursorRow := slices.IndexFunc(rows, func(r string) bool { return strings.Contains(r, "x = av") })
	popupRow := slices.IndexFunc(rows, func(r string) bool { return strings.Contains(r, "╭") })
	if popupRow != cursorRow+1 {
		t.Errorf("popup starts on row %d, want %d, just below the line being typed\n%s",
			popupRow, cursorRow+1, strings.Join(rows, "\n"))
	}
}

func TestCommandMenuListsEachCommandOnce(t *testing.T) {
	seen := map[string]bool{}
	for _, cmd := range EditorCommands {
		if seen[cmd.Name] {
			t.Errorf("%q is listed twice", cmd.Name)
		}
		seen[cmd.Name] = true
	}
}

func TestMenusFitTheTerminal(t *testing.T) {
	const w, h = 80, 24
	fits := func(t *testing.T, m Model, want string) {
		t.Helper()
		rows := screen(m)
		if len(rows) != h {
			t.Errorf("menu draws %d rows in a %d row terminal", len(rows), h)
		}
		if visible := strings.Join(rows[:min(len(rows), h)], "\n"); !strings.Contains(visible, want) || !strings.Contains(visible, "╰") {
			t.Errorf("want %q and the bottom border on screen:\n%s", want, visible)
		}
	}

	t.Run("commands", func(t *testing.T) {
		m := send(openEditor(t, "a = 1\n", w, h), press(tea.KeyF1))
		fits(t, m, "Ctrl+N")
		for range len(EditorCommands) {
			m = send(m, press(tea.KeyDown))
		}
		fits(t, m, "Full Help")
	})

	t.Run("help", func(t *testing.T) {
		m := openEditor(t, "a = 1\n", w, h)
		m.enterHelp()
		fits(t, m, "Ctrl+N")
		for range 11 {
			m = send(m, press(tea.KeyDown))
		}
		fits(t, m, "▸")
		for range 5 {
			m = send(m, press(tea.KeyPgDown))
		}
		fits(t, m, "Cancel / Close")
	})
}

func TestDeleteWord(t *testing.T) {
	for _, key := range []tea.KeyPressMsg{
		{Code: tea.KeyBackspace, Mod: tea.ModCtrl},
		{Code: tea.KeyBackspace, Mod: tea.ModAlt},
		{Code: 'w', Mod: tea.ModCtrl},
	} {
		t.Run(key.String(), func(t *testing.T) {
			m := send(pressRunes(openEditor(t, "", 100, 24), "price + shipping"), key, evalDebounceMsg{editBufSnapshot: "price + "})
			if got := m.GetLines()[0]; got != "price + " {
				t.Errorf("line = %q, want %q", got, "price + ")
			}
			m = send(m, tea.KeyPressMsg{Code: 'z', Mod: tea.ModCtrl})
			if got := m.GetLines()[0]; got != "price + shipping" {
				t.Errorf("after undo line = %q, want %q", got, "price + shipping")
			}
		})
	}
}

func TestSelectAllThenArrowKeepsEveryLine(t *testing.T) {
	for _, key := range []rune{tea.KeyLeft, tea.KeyRight, tea.KeyUp, tea.KeyDown} {
		t.Run(press(key).String(), func(t *testing.T) {
			m := pressRunes(openEditor(t, "a = 1\nb = 2\nc = 3\n", 100, 24), "z")
			m = send(m, tea.KeyPressMsg{Code: 'a', Mod: tea.ModSuper}, press(key), press(tea.KeyUp))
			if got, want := strings.Join(m.GetLines(), "|"), "za = 1|b = 2|c = 3"; got != want {
				t.Errorf("lines = %q, want %q", got, want)
			}
		})
	}
}

func TestSaveAndExportRightAfterTypingKeepTheLastKeys(t *testing.T) {
	path := filepath.Join(t.TempDir(), "budget.cm")
	m := openEditor(t, "a = 1\n", 100, 24)
	m.filepath = path
	m = pressRunes(send(m, press(tea.KeyEnd)), "2")

	// No debounce message has arrived yet, as when Ctrl+S follows fast typing.
	exported := m
	exported.exportFile(path+".export.cm", "cm")
	m = send(m, tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})

	for _, file := range []string{path, path + ".export.cm"} {
		got, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(string(got), "a = 12\n") {
			t.Errorf("%s = %q, want it to start with %q", filepath.Base(file), got, "a = 12\n")
		}
	}
	if m = send(m, evalDebounceMsg{editBufSnapshot: "a = 12"}); m.IsModified() {
		t.Error("document is marked as changed right after saving")
	}
}

// defines reports whether the document gave name a value.
func defines(m Model, name string) bool {
	_, ok := m.eval.GetEnvironment().Get(name)
	return ok
}
