package editor

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/CalcMark/go-calcmark/v2/spec/document"
)

// Typing, then selecting before the 100ms eval debounce fires, used to
// select from the document's old line: deleting the selection then threw
// the typed text away. TestEditorCatwalkShiftSelection hit this whenever a
// busy machine kept the debounce from firing in time.
func TestSelectingRightAfterTypingKeepsTheTypedText(t *testing.T) {
	doc, err := document.NewDocument("y = 20\n")
	if err != nil {
		t.Fatal(err)
	}
	m := New(doc)
	m.width, m.height = 80, 24
	press := func(k tea.KeyPressMsg) {
		next, _ := m.Update(k)
		m = next.(Model)
	}

	press(tea.KeyPressMsg{Code: tea.KeyRight})
	press(tea.KeyPressMsg{Code: '#', Text: "#"})
	press(tea.KeyPressMsg{Code: '#', Text: "#"})
	if m.editBuf != "y## = 20" {
		t.Fatalf("after typing: editBuf = %q, want %q", m.editBuf, "y## = 20")
	}
	// No evalDebounceMsg: the user selects before the timer fires.
	for range 3 {
		press(tea.KeyPressMsg{Code: tea.KeyRight, Mod: tea.ModShift})
	}
	press(tea.KeyPressMsg{Code: tea.KeyBackspace})

	if m.editBuf != "y##20" {
		t.Errorf("after deleting the selection: editBuf = %q, want %q (the typed ## kept)", m.editBuf, "y##20")
	}
}
