package lsp

import (
	"encoding/json"
	"strings"
	"sync"
	"testing"
	"time"

	protocol "github.com/tliron/glsp/protocol_3_16"
)

// An editor plugin (Obsidian) runs the server in the same process, with
// JSON in and out and no transport. These tests drive it the way the
// plugin does: by method name and JSON params.

const localNote = "---\ncalcmark:\n  globals:\n    rate: $20\n---\n# Notes\n\n```cm\nhours = 3\npay = hours * @globals.rate\n```\n"

func localCall(t *testing.T, l *Local, method string, params any) json.RawMessage {
	t.Helper()
	raw, err := json.Marshal(params)
	if err != nil {
		t.Fatal(err)
	}
	out, err := l.Handle(method, raw)
	if err != nil {
		t.Fatalf("%s: %v", method, err)
	}
	return out
}

func openLocal(t *testing.T, notify func(string, any)) *Local {
	t.Helper()
	l := NewLocal(notify)
	localCall(t, l, "textDocument/didOpen", protocol.DidOpenTextDocumentParams{
		TextDocument: protocol.TextDocumentItem{URI: "obsidian://vault/Notes.md", LanguageID: "markdown", Version: 1, Text: localNote},
	})
	return l
}

func TestLocal_CompletesFunctionsInsideAFence(t *testing.T) {
	l := openLocal(t, func(string, any) {})
	// Line 9 is "pay = hours * @globals.rate"; ask at its start for "sq".
	src := strings.Replace(localNote, "pay = hours", "x = sq\npay = hours", 1)
	localCall(t, l, "textDocument/didChange", map[string]any{
		"textDocument":   map[string]any{"uri": "obsidian://vault/Notes.md", "version": 2},
		"contentChanges": []map[string]any{{"text": src}},
	})
	out := localCall(t, l, "textDocument/completion", protocol.CompletionParams{
		TextDocumentPositionParams: protocol.TextDocumentPositionParams{
			TextDocument: protocol.TextDocumentIdentifier{URI: "obsidian://vault/Notes.md"},
			Position:     protocol.Position{Line: 9, Character: 6},
		},
	})
	if !strings.Contains(string(out), `"sqrt"`) {
		t.Errorf("want sqrt among completions, got %.300s", out)
	}
}

func TestLocal_HoverShowsAVariablesValue(t *testing.T) {
	l := openLocal(t, func(string, any) {})
	out := localCall(t, l, "textDocument/hover", protocol.HoverParams{
		TextDocumentPositionParams: protocol.TextDocumentPositionParams{
			TextDocument: protocol.TextDocumentIdentifier{URI: "obsidian://vault/Notes.md"},
			Position:     protocol.Position{Line: 9, Character: 1}, // on "pay"
		},
	})
	if !strings.Contains(string(out), "60") {
		t.Errorf("hover on pay should show $60, got %s", out)
	}
}

func TestLocal_PushesDiagnosticsForAnEdit(t *testing.T) {
	var mu sync.Mutex
	var published []string
	l := openLocal(t, func(method string, params any) {
		if method != protocol.ServerTextDocumentPublishDiagnostics {
			return
		}
		raw, _ := json.Marshal(params)
		mu.Lock()
		published = append(published, string(raw))
		mu.Unlock()
	})
	bad := strings.Replace(localNote, "hours = 3", "hours = nope + 1", 1)
	localCall(t, l, "textDocument/didChange", map[string]any{
		"textDocument":   map[string]any{"uri": "obsidian://vault/Notes.md", "version": 2},
		"contentChanges": []map[string]any{{"text": bad}},
	})
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		mu.Lock()
		last := ""
		if n := len(published); n > 0 {
			last = published[n-1]
		}
		mu.Unlock()
		if strings.Contains(last, "nope") {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Errorf("no diagnostic naming nope; published %v", published)
}

func TestLocal_RejectsAnUnknownMethod(t *testing.T) {
	l := NewLocal(func(string, any) {})
	if _, err := l.Handle("no/such", json.RawMessage(`{}`)); err == nil {
		t.Error("want an error for an unknown method")
	}
}
