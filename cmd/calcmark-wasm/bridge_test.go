package main

import (
	"encoding/json"
	"testing"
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
