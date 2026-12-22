package lsp

import (
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/tliron/glsp"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

func recordingContext(onNotify func(method string, params any)) *glsp.Context {
	return &glsp.Context{
		Notify: func(method string, params any) {
			if onNotify != nil {
				onNotify(method, params)
			}
		},
	}
}

func TestDidChange_IncrementalEventDoesNotPanic(t *testing.T) {
	s := NewServer()
	ctx := recordingContext(nil)
	uri := "file:///incremental.cm"

	if err := s.textDocumentDidOpen(ctx, &protocol.DidOpenTextDocumentParams{
		TextDocument: protocol.TextDocumentItem{
			URI:     uri,
			Version: 1,
			Text:    "x = 10\ny = x + 1\n",
		},
	}); err != nil {
		t.Fatalf("didOpen error: %v", err)
	}
	defer func() { _ = s.shutdown(ctx) }()

	// Incremental change replacing "10" with "42" on line 0 chars 4..6.
	rng := protocol.Range{
		Start: protocol.Position{Line: 0, Character: 4},
		End:   protocol.Position{Line: 0, Character: 6},
	}
	err := s.textDocumentDidChange(ctx, &protocol.DidChangeTextDocumentParams{
		TextDocument: protocol.VersionedTextDocumentIdentifier{
			TextDocumentIdentifier: protocol.TextDocumentIdentifier{URI: uri},
			Version:                2,
		},
		ContentChanges: []any{
			protocol.TextDocumentContentChangeEvent{
				Range: &rng,
				Text:  "42",
			},
		},
	})
	if err != nil {
		t.Fatalf("didChange incremental error: %v", err)
	}

	got := s.getDocument(uri).getSource()
	want := "x = 42\ny = x + 1\n"
	if got != want {
		t.Errorf("source after incremental edit = %q, want %q", got, want)
	}
}

func TestDidOpen_TooLargeEmitsDiagnostic(t *testing.T) {
	s := NewServer()
	var gotDiags []protocol.PublishDiagnosticsParams
	ctx := recordingContext(func(method string, params any) {
		if method == protocol.ServerTextDocumentPublishDiagnostics {
			if p, ok := params.(protocol.PublishDiagnosticsParams); ok {
				gotDiags = append(gotDiags, p)
			}
		}
	})

	uri := "file:///huge.cm"
	huge := strings.Repeat("x = 1\n", (maxDocumentSize/6)+100)
	if err := s.textDocumentDidOpen(ctx, &protocol.DidOpenTextDocumentParams{
		TextDocument: protocol.TextDocumentItem{
			URI:     uri,
			Version: 1,
			Text:    huge,
		},
	}); err != nil {
		t.Fatalf("didOpen error: %v", err)
	}

	if len(gotDiags) != 1 || len(gotDiags[0].Diagnostics) != 1 {
		t.Fatalf("expected 1 publishDiagnostics with 1 diagnostic, got %+v", gotDiags)
	}
	d := gotDiags[0].Diagnostics[0]
	if d.Code == nil || d.Code.Value != "document_too_large" {
		t.Errorf("expected diagnostic code document_too_large, got %+v", d.Code)
	}
	if s.getDocument(uri) != nil {
		t.Errorf("expected oversized document not to be stored")
	}
}

func TestDefinition_SkipsFrontmatterProseAndComparisons(t *testing.T) {
	s := NewServer()
	ctx := recordingContext(nil)
	uri := "file:///def.cm"
	source := strings.Join([]string{
		"---",
		"x = 1",
		"---",
		"# x = 1",
		"",
		"```python",
		"x = 999",
		"```",
		"",
		"x == 5",
		"x = 10",
		"y = x + 1",
	}, "\n")

	if err := s.textDocumentDidOpen(ctx, &protocol.DidOpenTextDocumentParams{
		TextDocument: protocol.TextDocumentItem{
			URI:     uri,
			Version: 1,
			Text:    source,
		},
	}); err != nil {
		t.Fatalf("didOpen error: %v", err)
	}
	defer func() { _ = s.shutdown(ctx) }()

	// Cursor on `x` in `y = x + 1` (line 11, char 4).
	res, err := s.textDocumentDefinition(ctx, &protocol.DefinitionParams{
		TextDocumentPositionParams: protocol.TextDocumentPositionParams{
			TextDocument: protocol.TextDocumentIdentifier{URI: uri},
			Position:     protocol.Position{Line: 11, Character: 4},
		},
	})
	if err != nil {
		t.Fatalf("textDocumentDefinition error: %v", err)
	}
	loc, ok := res.(protocol.Location)
	if !ok {
		t.Fatalf("expected protocol.Location, got %T (%v)", res, res)
	}
	// Line 10 is `x = 10` (0-indexed).
	if loc.Range.Start.Line != 10 {
		t.Errorf("definition jumped to line %d, want line 10 (`x = 10`)", loc.Range.Start.Line)
	}
}

func TestDidClose_RemovesStateAndStopsHover(t *testing.T) {
	s := NewServer()
	ctx := recordingContext(nil)
	uri := "file:///close.cm"

	if err := s.textDocumentDidOpen(ctx, &protocol.DidOpenTextDocumentParams{
		TextDocument: protocol.TextDocumentItem{
			URI:     uri,
			Version: 1,
			Text:    "price = 100\n",
		},
	}); err != nil {
		t.Fatalf("didOpen error: %v", err)
	}

	h, err := s.hoverHandle(&protocol.HoverParams{
		TextDocumentPositionParams: protocol.TextDocumentPositionParams{
			TextDocument: protocol.TextDocumentIdentifier{URI: uri},
			Position:     protocol.Position{Line: 0, Character: 1},
		},
	})
	if err != nil || h == nil {
		t.Fatalf("expected hover before close, got (%v, %v)", h, err)
	}

	if err := s.textDocumentDidClose(ctx, &protocol.DidCloseTextDocumentParams{
		TextDocument: protocol.TextDocumentIdentifier{URI: uri},
	}); err != nil {
		t.Fatalf("didClose error: %v", err)
	}

	h, err = s.hoverHandle(&protocol.HoverParams{
		TextDocumentPositionParams: protocol.TextDocumentPositionParams{
			TextDocument: protocol.TextDocumentIdentifier{URI: uri},
			Position:     protocol.Position{Line: 0, Character: 1},
		},
	})
	if err != nil || h != nil {
		t.Fatalf("expected nil hover after close, got (%v, %v)", h, err)
	}
}

func TestConcurrent_DidChangeCloseAndShutdown_NoRaceOrPostCloseNotify(t *testing.T) {
	s := NewServer()
	uri := "file:///race.cm"

	var closed atomic.Bool
	var postCloseNotifies atomic.Int64

	ctx := recordingContext(func(_ string, _ any) {
		if closed.Load() {
			postCloseNotifies.Add(1)
		}
	})

	if err := s.textDocumentDidOpen(ctx, &protocol.DidOpenTextDocumentParams{
		TextDocument: protocol.TextDocumentItem{
			URI:     uri,
			Version: 1,
			Text:    "a = 1\n",
		},
	}); err != nil {
		t.Fatalf("didOpen error: %v", err)
	}

	// Drive concurrent didChange, hover, semanticTokens, and didOpen bursts,
	// then close the document and ensure zero notifications fire after close.
	var wg sync.WaitGroup
	for g := range 4 {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := range 20 {
				_ = s.textDocumentDidChange(ctx, &protocol.DidChangeTextDocumentParams{
					TextDocument: protocol.VersionedTextDocumentIdentifier{
						TextDocumentIdentifier: protocol.TextDocumentIdentifier{URI: uri},
						Version:                protocol.Integer(id*100 + i + 2),
					},
					ContentChanges: []any{
						protocol.TextDocumentContentChangeEventWhole{
							Text: "a = 10\nb = a * 2\n",
						},
					},
				})
				_, _ = s.hoverHandle(&protocol.HoverParams{
					TextDocumentPositionParams: protocol.TextDocumentPositionParams{
						TextDocument: protocol.TextDocumentIdentifier{URI: uri},
						Position:     protocol.Position{Line: 0, Character: 0},
					},
				})
				_, _ = s.textDocumentSemanticTokensFull(ctx, &protocol.SemanticTokensParams{
					TextDocument: protocol.TextDocumentIdentifier{URI: uri},
				})
			}
		}(g)
	}
	wg.Wait()

	if err := s.textDocumentDidClose(ctx, &protocol.DidCloseTextDocumentParams{
		TextDocument: protocol.TextDocumentIdentifier{URI: uri},
	}); err != nil {
		t.Fatalf("didClose error: %v", err)
	}
	closed.Store(true)

	// Wait past debounceDelay to verify no timer fires after didClose.
	time.Sleep(debounceDelay + 60*time.Millisecond)
	if n := postCloseNotifies.Load(); n != 0 {
		t.Fatalf("received %d notifications after didClose, want 0", n)
	}

	// Also verify shutdown stops pending timers cleanly.
	closed.Store(false)
	_ = s.textDocumentDidOpen(ctx, &protocol.DidOpenTextDocumentParams{
		TextDocument: protocol.TextDocumentItem{
			URI:     uri,
			Version: 1,
			Text:    "a = 1\n",
		},
	})
	_ = s.textDocumentDidChange(ctx, &protocol.DidChangeTextDocumentParams{
		TextDocument: protocol.VersionedTextDocumentIdentifier{
			TextDocumentIdentifier: protocol.TextDocumentIdentifier{URI: uri},
			Version:                2,
		},
		ContentChanges: []any{
			protocol.TextDocumentContentChangeEventWhole{Text: "a = 2\n"},
		},
	})
	if err := s.shutdown(ctx); err != nil {
		t.Fatalf("shutdown error: %v", err)
	}
	closed.Store(true)
	time.Sleep(debounceDelay + 60*time.Millisecond)
	if n := postCloseNotifies.Load(); n != 0 {
		t.Fatalf("received %d notifications after shutdown, want 0", n)
	}
}

func TestExecuteCommandAndSemanticTokensFull(t *testing.T) {
	s := NewServer()
	ctx := recordingContext(nil)
	uri := "file:///cmd.cm"

	if err := s.textDocumentDidOpen(ctx, &protocol.DidOpenTextDocumentParams{
		TextDocument: protocol.TextDocumentItem{
			URI:     uri,
			Version: 1,
			Text:    "price = $100\ntax = price * 10%\n",
		},
	}); err != nil {
		t.Fatalf("didOpen error: %v", err)
	}
	defer func() { _ = s.shutdown(ctx) }()

	// textDocument/semanticTokens/full must return encoded token data.
	tokens, err := s.textDocumentSemanticTokensFull(ctx, &protocol.SemanticTokensParams{
		TextDocument: protocol.TextDocumentIdentifier{URI: uri},
	})
	if err != nil {
		t.Fatalf("semanticTokens/full error: %v", err)
	}
	if tokens == nil || len(tokens.Data) == 0 || len(tokens.Data)%5 != 0 {
		t.Fatalf("expected non-empty multiple-of-5 semantic tokens, got %+v", tokens)
	}

	// workspace/executeCommand for calcmark.frontmatter.setGlobal returns a WorkspaceEdit.
	res, err := s.executeCommand(ctx, &protocol.ExecuteCommandParams{
		Command: "calcmark.frontmatter.setGlobal",
		Arguments: []any{
			map[string]any{
				"uri":     uri,
				"version": 1,
				"name":    "tax_rate",
				"value":   "8%",
			},
		},
	})
	if err != nil {
		t.Fatalf("executeCommand(setGlobal) error: %v", err)
	}
	edit, ok := res.(protocol.WorkspaceEdit)
	if !ok || len(edit.DocumentChanges) == 0 {
		t.Fatalf("expected non-empty WorkspaceEdit.DocumentChanges for %s, got %#v", uri, res)
	}
	tde, ok := edit.DocumentChanges[0].(protocol.TextDocumentEdit)
	if !ok || tde.TextDocument.URI != uri || len(tde.Edits) == 0 {
		t.Fatalf("expected TextDocumentEdit for %s, got %#v", uri, edit.DocumentChanges[0])
	}
	te, ok := tde.Edits[0].(protocol.TextEdit)
	if !ok || !strings.Contains(te.NewText, "tax_rate: 8%") {
		t.Fatalf("expected TextEdit inserting tax_rate: 8%%, got %#v", tde.Edits[0])
	}
}
