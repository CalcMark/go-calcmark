package editor

import (
	"fmt"
	"runtime"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/CalcMark/go-calcmark/v2/spec/document"
)

// liveHeap returns the bytes still reachable after a full collection.
func liveHeap() int64 {
	runtime.GC()
	runtime.GC()
	var s runtime.MemStats
	runtime.ReadMemStats(&s)
	return int64(s.HeapAlloc)
}

// editRound types on a calculation and on a prose line, evaluates, scrolls,
// resizes and undoes, drawing a frame after every step.
func editRound(m tea.Model, i int) tea.Model {
	send := func(msgs ...tea.Msg) {
		for _, msg := range msgs {
			m, _ = m.Update(msg)
			_ = m.View()
		}
	}
	key := func(code rune, mod tea.KeyMod) tea.Msg { return tea.KeyPressMsg{Code: code, Mod: mod} }
	send(key(tea.KeyDown, 0), key(tea.KeyEnd, 0))
	for _, c := range fmt.Sprint(i) {
		send(tea.KeyPressMsg{Code: c, Text: string(c)})
	}
	send(evalDebounceMsg{editBufSnapshot: m.(Model).editBuf})
	send(tea.MouseWheelMsg{Button: tea.MouseWheelDown}, tea.WindowSizeMsg{Width: 100 + i%2*20, Height: 40})
	send(key('z', tea.ModCtrl))
	if i%8 == 7 {
		send(key(tea.KeyHome, tea.ModCtrl))
	}
	return m
}

// A long session must not hold on to more and more memory, and must not leave
// goroutines behind.
func TestLongSessionMemoryStaysFlat(t *testing.T) {
	doc, err := document.NewDocument(benchFrontmatter + benchDoc(12))
	if err != nil {
		t.Fatal(err)
	}
	var m tea.Model = New(doc)
	m, _ = m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	for i := range 100 {
		m = editRound(m, i)
	}
	goroutines, start := runtime.NumGoroutine(), liveHeap()
	for i := range 300 {
		m = editRound(m, 100+i)
	}
	grown := liveHeap() - start
	t.Logf("300 rounds grew the heap by %d KB", grown/1024)
	if grown > 4<<20 {
		t.Errorf("300 rounds of editing grew the heap by %d KB", grown/1024)
	}
	if now := runtime.NumGoroutine(); now > goroutines {
		t.Errorf("goroutines grew from %d to %d", goroutines, now)
	}
	runtime.KeepAlive(m)
}

// Some edits store the whole document before and after. A thousand of those
// on a large document must not add up to gigabytes.
func TestUndoHistoryMemoryIsBounded(t *testing.T) {
	m := NewUndoManager(1000)
	start := liveHeap()
	for i := range 400 {
		before := strings.Repeat(string(rune('a'+i%26)), 500_000)
		m.AddOperation(EditOperation{Type: OpDocReplace, OldText: before, NewText: strings.Clone(before)})
		m.CommitBatch()
	}
	if grown := (liveHeap() - start) >> 20; grown > 100 {
		t.Errorf("400 whole-document edits of 0.5 MB hold %d MB", grown)
	}
	if !m.HasUndo() || m.HistorySize() < 10 {
		t.Errorf("only %d undo steps left", m.HistorySize())
	}
}

// A document with more prose lines than the renderer remembers must still not
// be rendered again for every frame.
func TestLongProseIsNotRenderedEveryFrame(t *testing.T) {
	var prose strings.Builder
	for i := range 5000 {
		fmt.Fprintf(&prose, "Line %d\n\n", i)
		if i%30 == 0 {
			fmt.Fprintf(&prose, "value_%d = %d\n\n", i, i)
		}
	}
	doc, err := document.NewDocument(prose.String())
	if err != nil {
		t.Fatal(err)
	}
	editor := New(doc)
	editor.previewMode = PreviewRendered
	var m tea.Model = editor
	m, _ = m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	_ = m.View()
	if perLine := testing.AllocsPerRun(1, func() { _ = m.View() }) / 5000; perLine > 20 {
		t.Errorf("drawing the same document again took %.0f allocations per line", perLine)
	}
}

// allocsPerCursorKey counts what one cursor key and its frame allocate.
func allocsPerCursorKey(t *testing.T, sections int) float64 {
	t.Helper()
	doc, err := document.NewDocument(benchDoc(sections))
	if err != nil {
		t.Fatal(err)
	}
	var m tea.Model = New(doc)
	m, _ = m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	down := true
	step := func() {
		code := tea.KeyUp
		if down {
			code = tea.KeyDown
		}
		down = !down
		m, _ = m.Update(tea.KeyPressMsg{Code: code})
		_ = m.View()
	}
	step()
	return testing.AllocsPerRun(10, step)
}

// Moving the cursor draws one screen, so the lines off screen should cost
// next to nothing.
func TestCursorKeyCostBarelyGrowsWithTheDocument(t *testing.T) {
	small, large := allocsPerCursorKey(t, 12), allocsPerCursorKey(t, 125)
	if perLine := (large - small) / (113 * 8); perLine > 8 {
		t.Errorf("each extra line costs %.1f allocations per key press (%.0f, then %.0f)", perLine, small, large)
	}
}
