package lsp

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	implDoc "github.com/CalcMark/go-calcmark/v2/impl/document"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

// localAnswer opens source in a server and sends it one request, both as
// JSON, the way an editor does.
func localAnswer(t *testing.T, source, method string, params any, answer any) []protocol.Diagnostic {
	t.Helper()
	var published []protocol.Diagnostic
	l := NewLocal(func(m string, p any) {
		if m == protocol.ServerTextDocumentPublishDiagnostics {
			published = p.(protocol.PublishDiagnosticsParams).Diagnostics
		}
	})
	send := func(method string, params any) json.RawMessage {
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
	send("textDocument/didOpen", protocol.DidOpenTextDocumentParams{
		TextDocument: protocol.TextDocumentItem{URI: "file:///a.cm", LanguageID: "calcmark", Version: 1, Text: source},
	})
	if p, ok := params.(protocol.CodeActionParams); ok {
		p.Context.Diagnostics = published
		params = p
	}
	if method != "" {
		if err := json.Unmarshal(send(method, params), answer); err != nil {
			t.Fatal(err)
		}
	}
	return published
}

// fixedSources is source after each quick fix the server offers for it.
func fixedSources(t *testing.T, source string) []string {
	t.Helper()
	var actions []struct {
		Title string
		Edit  protocol.WorkspaceEdit
	}
	localAnswer(t, source, "textDocument/codeAction", protocol.CodeActionParams{
		TextDocument: protocol.TextDocumentIdentifier{URI: "file:///a.cm"},
	}, &actions)
	var out []string
	for _, a := range actions {
		lines := strings.Split(source, "\n")
		e := a.Edit.Changes["file:///a.cm"][0]
		line := lines[e.Range.Start.Line]
		lines[e.Range.Start.Line] = line[:e.Range.Start.Character] + e.NewText + line[e.Range.End.Character:]
		out = append(out, strings.Join(lines, "\n"))
	}
	return out
}

// Every "did you mean" fix has to survive the trip to the editor and back,
// where glsp drops the diagnostic's code.
func TestQuickFixesWorkOverTheWire(t *testing.T) {
	tests := []struct{ code, source, want string }{
		{"undefined_variable", "price = 100\ntotal = pric * 2\n", "price = 100\ntotal = price * 2\n"},
		{implDoc.DiagHyphenatedName, "days_in-year = 365\n", "days_in_year = 365\n"},
	}
	for _, tt := range tests {
		t.Run(tt.code, func(t *testing.T) {
			if got := fixedSources(t, tt.source); !slices.Equal(got, []string{tt.want}) {
				t.Errorf("fixes give %q, want %q", got, tt.want)
			}
		})
	}
}
