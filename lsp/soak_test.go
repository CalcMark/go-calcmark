package lsp

import (
	"fmt"
	"runtime"
	"testing"
	"time"

	"github.com/tliron/glsp"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

// An editor opens, edits and closes documents all day. A closed document must
// leave nothing behind: no text, no timer and no goroutine.
func TestClosedDocumentsAreReleased(t *testing.T) {
	s := NewServer()
	ctx := &glsp.Context{Notify: func(string, any) {}}
	text := mixedDocument(50)

	session := func(i int) {
		uri := fmt.Sprintf("file:///doc%d.cm", i)
		if err := s.textDocumentDidOpen(ctx, &protocol.DidOpenTextDocumentParams{
			TextDocument: protocol.TextDocumentItem{URI: uri, Version: 1, Text: text},
		}); err != nil {
			t.Fatal(err)
		}
		for v := range 5 {
			change := &protocol.DidChangeTextDocumentParams{
				ContentChanges: []any{protocol.TextDocumentContentChangeEventWhole{Text: text + fmt.Sprintf("x%d = %d\n", i, v)}},
			}
			change.TextDocument.URI = uri
			change.TextDocument.Version = protocol.Integer(v + 2)
			if err := s.textDocumentDidChange(ctx, change); err != nil {
				t.Fatal(err)
			}
		}
		if i%10 == 0 {
			time.Sleep(debounceDelay + 20*time.Millisecond) // let some edits evaluate
		}
		if err := s.textDocumentDidClose(ctx, &protocol.DidCloseTextDocumentParams{
			TextDocument: protocol.TextDocumentIdentifier{URI: uri},
		}); err != nil {
			t.Fatal(err)
		}
	}
	liveHeap := func() int64 {
		runtime.GC()
		runtime.GC()
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		return int64(m.HeapAlloc)
	}

	for i := range 10 {
		session(i)
	}
	time.Sleep(debounceDelay + 20*time.Millisecond)
	goroutines, start := runtime.NumGoroutine(), liveHeap()
	for i := range 100 {
		session(10 + i)
	}
	time.Sleep(debounceDelay + 20*time.Millisecond)

	if n := len(s.documents); n != 0 {
		t.Errorf("%d closed documents are still held", n)
	}
	if grown := (liveHeap() - start) >> 10; grown > 1024 {
		t.Errorf("100 closed documents left %d KB behind", grown)
	}
	if now := runtime.NumGoroutine(); now > goroutines {
		t.Errorf("goroutines grew from %d to %d", goroutines, now)
	}
}
