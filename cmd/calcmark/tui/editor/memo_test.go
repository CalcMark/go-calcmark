package editor

import (
	"slices"
	"testing"
)

func TestMemoForgetsWhatIsNoLongerDrawn(t *testing.T) {
	c := newMemo[int, int](10)
	computed := 0
	frame := func(keys ...int) {
		c.nextFrame()
		for _, k := range keys {
			if got := c.get(k, func() int { computed++; return k * 2 }); got != k*2 {
				t.Fatalf("get(%d) = %d", k, got)
			}
		}
	}

	// More keys than the limit, frame after frame: computed only once.
	keys := make([]int, 25)
	for i := range keys {
		keys[i] = i
	}
	for range 5 {
		frame(keys...)
	}
	if computed != len(keys) {
		t.Errorf("computed %d values for %d keys", computed, len(keys))
	}

	// A new key every frame, as typing does: the memo stays small.
	for i := range 1000 {
		frame(100 + i)
	}
	if held := len(c.current) + len(c.previous); held > 25 {
		t.Errorf("holds %d values after 1,000 frames of one each", held)
	}

	c.clear()
	if len(c.current)+len(c.previous) != 0 {
		t.Error("clear left values behind")
	}
}

// The oldest steps go first, and undo then redo returns the same text.
func TestUndoKeepsTheNewestStepsWithinTheBudget(t *testing.T) {
	m := NewUndoManager(5)
	for i := range 8 {
		m.AddOperation(EditOperation{Type: OpInsert, NewText: string(rune('a' + i))})
		m.CommitBatch()
	}
	var undone []string
	for {
		batch, ok := m.Undo()
		if !ok {
			break
		}
		undone = append(undone, batch.Operations[0].NewText)
	}
	if want := []string{"h", "g", "f", "e", "d"}; !slices.Equal(undone, want) {
		t.Errorf("undid %v, want %v", undone, want)
	}
	for m.HasRedo() {
		m.Redo()
	}
	if m.HistorySize() != 5 || m.textBytes != 5 {
		t.Errorf("after redo: %d steps holding %d bytes", m.HistorySize(), m.textBytes)
	}
}
