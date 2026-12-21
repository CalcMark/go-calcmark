// Command calcmark-wasm is CalcMark compiled to WebAssembly for editor
// plugins (the Obsidian plugin in editors/obsidian-calcmark). It exposes
// calcmarkFenceResults(source, optionsJSON), which returns a note's fence
// results as JSON, and calcmarkLSP(method, paramsJSON), which runs one
// language server request in process (completion, hover, signature help,
// didOpen/didChange); the server's notifications, such as diagnostics, go
// to the JavaScript function calcmarkLSPNotify(method, paramsJSON) when
// one is set. Build it with:
//
//	GOOS=js GOARCH=wasm go build -o calcmark.wasm ./cmd/calcmark-wasm
package main

import (
	"encoding/json"
	"fmt"
	"os"

	calcmark "github.com/CalcMark/go-calcmark/v2"
	"github.com/CalcMark/go-calcmark/v2/lsp"
)

// bridgeOptions is the JSON a plugin passes; every field is optional.
type bridgeOptions struct {
	Locale           string `json:"locale"`
	DateFormat       string `json:"dateFormat"`
	PeriodDateFormat string `json:"periodDateFormat"`
}

type bridgeResult struct {
	Fences []calcmark.Fence `json:"fences"`
	Error  string           `json:"error,omitempty"`
}

// fenceResultsJSON evaluates source as an embedded document and returns
// {"fences": [...]} or {"error": "..."}. Pure; never panics on bad input.
func fenceResultsJSON(source, optionsJSON string) string {
	var opts bridgeOptions
	if optionsJSON != "" {
		if err := json.Unmarshal([]byte(optionsJSON), &opts); err != nil {
			return encode(bridgeResult{Fences: []calcmark.Fence{}, Error: "invalid options: " + err.Error()})
		}
	}
	fences, err := calcmark.FenceResults(source, calcmark.FenceOptions{
		Locale:           opts.Locale,
		DateFormat:       opts.DateFormat,
		PeriodDateFormat: opts.PeriodDateFormat,
	})
	if err != nil {
		return encode(bridgeResult{Fences: []calcmark.Fence{}, Error: err.Error()})
	}
	return encode(bridgeResult{Fences: fences})
}

func encode(r bridgeResult) string {
	out, err := json.Marshal(r)
	if err != nil {
		return `{"fences":[],"error":"internal: could not encode results"}`
	}
	return string(out)
}

// lspJSON runs one language server request and returns {"result": ...}
// or {"error": "..."}. Never panics on bad input.
func lspJSON(l *lsp.Local, method, params string) string {
	if params == "" {
		params = "{}"
	}
	result, err := l.Handle(method, json.RawMessage(params))
	if err != nil {
		out, _ := json.Marshal(map[string]string{"error": err.Error()})
		return string(out)
	}
	out, err := json.Marshal(map[string]json.RawMessage{"result": result})
	if err != nil {
		return `{"error":"internal: could not encode the result"}`
	}
	return string(out)
}

// guardNotify adapts the editor's notification function for lsp.NewLocal:
// params go as JSON, and a panic in the editor's handler drops that one
// notification instead of ending the program. In WebAssembly a JavaScript
// exception surfaces as a Go panic, and an unrecovered one stops the engine
// for the rest of the session.
func guardNotify(notify func(method, paramsJSON string)) func(method string, params any) {
	return func(method string, params any) {
		raw, err := json.Marshal(params)
		if err != nil {
			return
		}
		defer func() {
			if r := recover(); r != nil {
				fmt.Fprintf(os.Stderr, "calcmark: %s handler failed: %v\n", method, r)
			}
		}()
		notify(method, string(raw))
	}
}
