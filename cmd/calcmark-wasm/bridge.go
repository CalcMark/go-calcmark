// Command calcmark-wasm is CalcMark compiled to WebAssembly for editor
// plugins (the Obsidian plugin in editors/obsidian-calcmark). It exposes
// one function, calcmarkFenceResults(source, optionsJSON), that returns a
// note's fence results as JSON. Build it with:
//
//	GOOS=js GOARCH=wasm go build -o calcmark.wasm ./cmd/calcmark-wasm
package main

import (
	"encoding/json"

	calcmark "github.com/CalcMark/go-calcmark/v2"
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
