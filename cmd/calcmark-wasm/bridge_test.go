package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/CalcMark/go-calcmark/v2/lsp"
)

// The WASM build hands an editor plugin each fence's results as JSON.

type bridgeOut struct {
	Fences []struct {
		Line  int `json:"line"`
		Lines []struct {
			Result string `json:"result"`
		} `json:"lines"`
	} `json:"fences"`
	Error string `json:"error"`
}

func TestFenceResultsJSON_ReturnsFences(t *testing.T) {
	var out bridgeOut
	raw := fenceResultsJSON("# Note\n```cm\na = 2\n```\n```cm\nb = a * 3\n```\n", "")
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, raw)
	}
	if out.Error != "" || len(out.Fences) != 2 || out.Fences[1].Lines[0].Result != "6" || out.Fences[1].Line != 5 {
		t.Errorf("got %s", raw)
	}
}

func TestFenceResultsJSON_ReadsLocaleOption(t *testing.T) {
	var out bridgeOut
	raw := fenceResultsJSON("```cm\nx = 1234.5\n```\n", `{"locale":"de-DE"}`)
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		t.Fatal(err)
	}
	if got := out.Fences[0].Lines[0].Result; got != "1.234,5" {
		t.Errorf("got %q", got)
	}
}

func TestFenceResultsJSON_BadOptionsAreAnError(t *testing.T) {
	var out bridgeOut
	if err := json.Unmarshal([]byte(fenceResultsJSON("", "{")), &out); err != nil || out.Error == "" {
		t.Errorf("want an error field, got %+v (%v)", out, err)
	}
}

// The plugin also talks to the language server through the bridge, for
// completion, hover and diagnostics inside a note's fences.
func TestLSPJSON_AnswersARequest(t *testing.T) {
	l := lsp.NewLocal(func(string, any) {})
	open := `{"textDocument":{"uri":"obsidian://v/N.md","languageId":"markdown","version":1,"text":"` + "```cm\\na = 2\\n```\\n" + `"}}`
	if out := lspJSON(l, "textDocument/didOpen", open); out != `{"result":null}` {
		t.Fatalf("didOpen: %s", out)
	}
	out := lspJSON(l, "textDocument/hover", `{"textDocument":{"uri":"obsidian://v/N.md"},"position":{"line":1,"character":0}}`)
	var reply struct {
		Result json.RawMessage `json:"result"`
		Error  string          `json:"error"`
	}
	if err := json.Unmarshal([]byte(out), &reply); err != nil || reply.Error != "" || len(reply.Result) < 10 {
		t.Errorf("hover: %s", out)
	}
}

func TestLSPJSON_ReportsErrors(t *testing.T) {
	l := lsp.NewLocal(func(string, any) {})
	if out := lspJSON(l, "no/such", `{}`); !strings.Contains(out, `"error"`) {
		t.Errorf("got %s", out)
	}
}

// A notification handler in the editor that throws (CodeMirror refuses an
// update made while another is running) must not take the engine down: in
// WebAssembly that panic ends the Go program for the rest of the session.
func TestLSPJSON_SurvivesANotifyHandlerThatPanics(t *testing.T) {
	calls := 0
	server := lsp.NewLocal(guardNotify(func(method, params string) {
		calls++
		panic("Calls to EditorView.update are not allowed while an update is in progress")
	}))
	open := `{"textDocument":{"uri":"file:///n.md","languageId":"markdown","version":1,"text":"` + "```cm\\na = nope\\n```\\n" + `"}}`
	if out := lspJSON(server, "textDocument/didOpen", open); strings.Contains(out, `"error"`) {
		t.Fatalf("didOpen failed: %s", out)
	}
	if calls == 0 {
		t.Fatal("the diagnostics notification never reached the handler")
	}
	out := lspJSON(server, "textDocument/completion", `{"textDocument":{"uri":"file:///n.md"},"position":{"line":1,"character":5}}`)
	if !strings.Contains(out, `"result"`) {
		t.Errorf("the server stopped answering after the handler panicked: %s", out)
	}
}

func TestGuardNotify_PassesParamsAsJSON(t *testing.T) {
	var gotMethod, gotParams string
	guardNotify(func(method, params string) { gotMethod, gotParams = method, params })("textDocument/publishDiagnostics", map[string]int{"version": 2})
	if gotMethod != "textDocument/publishDiagnostics" || gotParams != `{"version":2}` {
		t.Errorf("got %q %q", gotMethod, gotParams)
	}
}
