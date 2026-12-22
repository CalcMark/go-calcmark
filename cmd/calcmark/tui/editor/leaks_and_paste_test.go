package editor

import (
	"os"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/CalcMark/go-calcmark/v2/spec/document"
)

func TestPasteMsg_SingleMultiANSIAndSizeLimit(t *testing.T) {
	t.Run("single-line paste", func(t *testing.T) {
		doc, err := document.NewDocument("x = \n")
		if err != nil {
			t.Fatal(err)
		}
		m := New(doc)
		m.cursorLine = 0
		m.cursorCol = 4

		updated, _ := m.Update(tea.PasteMsg{Content: "42"})
		m = updated.(Model)
		if !m.editBufLoaded || m.editBuf != "x = 42" {
			t.Fatalf("editBuf = %q (loaded=%v), want %q", m.editBuf, m.editBufLoaded, "x = 42")
		}
		m.saveCurrentLine(true)
		lines := m.GetLines()
		if len(lines) == 0 || lines[0] != "x = 42" {
			t.Fatalf("line 0 after sync = %q, want %q", lines[0], "x = 42")
		}
	})

	t.Run("multi-line paste", func(t *testing.T) {
		doc, err := document.NewDocument("")
		if err != nil {
			t.Fatal(err)
		}
		m := New(doc)

		updated, _ := m.Update(tea.PasteMsg{Content: "a = 10\nb = a * 2"})
		m = updated.(Model)
		lines := m.GetLines()
		if len(lines) < 2 || lines[0] != "a = 10" || lines[1] != "b = a * 2" {
			t.Fatalf("unexpected lines after multi-line paste: %#v", lines)
		}
	})

	t.Run("strips ANSI escapes", func(t *testing.T) {
		doc, err := document.NewDocument("")
		if err != nil {
			t.Fatal(err)
		}
		m := New(doc)

		updated, _ := m.Update(tea.PasteMsg{Content: "\x1b[31mprice = 99\x1b[0m"})
		m = updated.(Model)
		if !m.editBufLoaded || m.editBuf != "price = 99" {
			t.Fatalf("expected ANSI-stripped editBuf %q, got %q (loaded=%v)", "price = 99", m.editBuf, m.editBufLoaded)
		}
		m.saveCurrentLine(true)
		lines := m.GetLines()
		if len(lines) == 0 || lines[0] != "price = 99" {
			t.Fatalf("expected ANSI-stripped paste %q after sync, got %q", "price = 99", lines[0])
		}
	})

	t.Run("rejects paste over 1MB", func(t *testing.T) {
		doc, err := document.NewDocument("a = 1\n")
		if err != nil {
			t.Fatal(err)
		}
		m := New(doc)

		oversized := strings.Repeat("x", maxPasteSize+10)
		updated, _ := m.Update(tea.PasteMsg{Content: oversized})
		m = updated.(Model)
		if !m.statusIsErr || !strings.Contains(m.statusMsg, "too large") {
			t.Fatalf("expected too-large error status, got err=%v msg=%q", m.statusIsErr, m.statusMsg)
		}
		lines := m.GetLines()
		if len(lines) == 0 || lines[0] != "a = 1" {
			t.Fatalf("oversized paste should leave document unchanged, got %#v", lines)
		}
	})
}

func TestUndoManager_ClearAndPopZeroBackingSlices(t *testing.T) {
	um := NewUndoManager(4)
	um.AddOperation(EditOperation{Type: OpDocReplace, OldText: "old1", NewText: "new1"})
	um.CommitBatch()
	um.AddOperation(EditOperation{Type: OpDocReplace, OldText: "old2", NewText: "new2"})
	um.CommitBatch()

	// Undo pops slot 1 and should zero m.history[1] while moving it to redoStack.
	batch, ok := um.Undo()
	if !ok || len(batch.Operations) != 1 || batch.Operations[0].NewText != "new2" {
		t.Fatalf("unexpected undo batch: %+v, ok=%v", batch, ok)
	}
	if um.history[1].Operations != nil {
		t.Errorf("expected vacated history slot to be zeroed after Undo, got %+v", um.history[1])
	}

	// AddOperation truncates redoStack and should zero the underlying slot.
	redoBacked := um.redoStack[:cap(um.redoStack)]
	um.AddOperation(EditOperation{Type: OpInsert, NewText: "fresh"})
	if redoBacked[0].Operations != nil {
		t.Errorf("expected truncated redoStack backing slot to be zeroed, got %+v", redoBacked[0])
	}

	// Clear zeroes history, redoStack, and current.
	um.CommitBatch()
	um.AddOperation(EditOperation{Type: OpInsert, NewText: "uncommitted"})
	currentBacked := um.current[:cap(um.current)]
	um.Clear()
	if um.HasUndo() || um.HasRedo() || um.CurrentBatchSize() != 0 {
		t.Fatalf("expected empty UndoManager after Clear")
	}
	for i, h := range um.history {
		if h.Operations != nil {
			t.Errorf("expected history[%d] zeroed after Clear, got %+v", i, h)
		}
	}
	if currentBacked[0].NewText != "" {
		t.Errorf("expected current backing slot zeroed after Clear, got %+v", currentBacked[0])
	}
}

func TestRenderedBlockCache_LRUEvictionAndClear(t *testing.T) {
	cache := NewRenderedBlockCache(2)
	cache.Render("b1", []string{"# One"}, 40)
	cache.Render("b2", []string{"# Two"}, 40)
	if cache.Len() != 2 {
		t.Fatalf("Len() = %d, want 2", cache.Len())
	}

	// Touch b1 so b2 becomes the least recently used entry.
	cache.Render("b1", []string{"# One"}, 40)
	// Adding b3 must evict b2, keeping b1 and b3.
	cache.Render("b3", []string{"# Three"}, 40)
	if cache.Len() != 2 {
		t.Fatalf("Len() after eviction = %d, want 2", cache.Len())
	}
	if _, hasB2 := cache.entries[cacheKey{blockID: "b2", content: "# Two", width: 40}]; hasB2 {
		t.Error("expected LRU entry b2 to be evicted")
	}
	if _, hasB1 := cache.entries[cacheKey{blockID: "b1", content: "# One", width: 40}]; !hasB1 {
		t.Error("expected recently-touched entry b1 to remain cached")
	}

	cache.Clear()
	if cache.Len() != 0 || cache.order.Len() != 0 {
		t.Fatalf("expected empty cache and list after Clear, got map=%d list=%d", cache.Len(), cache.order.Len())
	}
}

func TestModel_SetDebugKeysAndClose(t *testing.T) {
	t.Cleanup(func() { _ = os.Remove("/tmp/cm-keys.log") })
	doc, err := document.NewDocument("x = 1\n")
	if err != nil {
		t.Fatal(err)
	}
	m := New(doc)
	m.SetDebugKeys(true)
	if m.debugKeyFile == nil {
		t.Fatal("expected debugKeyFile to be opened when SetDebugKeys(true)")
	}
	m.SetDebugKeys(false)
	if m.debugKeyFile != nil {
		t.Fatal("expected debugKeyFile to be closed and cleared on SetDebugKeys(false)")
	}

	// Close() on already-closed model is a safe no-op.
	if err := m.Close(); err != nil {
		t.Fatalf("Close() on nil debugKeyFile returned error: %v", err)
	}
}
