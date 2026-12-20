package lsp

import (
	"strings"
	"testing"
)

// A .cm that declares calcmark.mode: embedded reads only its cm fences: the
// bare `rent = 40 * 25` is prose, fence lines are calc, and diagnostics land
// on their host lines even though fence delimiters belong to no block.
const embeddedModeSource = "---\ncalcmark:\n  mode: embedded\n---\n# Budget\n\nrent = 40 * 25\n\n```cm\nweeks = days / 7\nhello there\n```\n"

func TestEmbeddedMode_BareCalcLineIsProse(t *testing.T) {
	prose := lineIsProse(NewServer().evaluate(embeddedModeSource))
	for line, want := range map[int]bool{6: true, 9: false, 10: false} {
		if got, ok := prose[line]; !ok || got != want {
			t.Errorf("line %d prose = %v (known %v), want %v", line, got, ok, want)
		}
	}
}

func TestEmbeddedMode_DiagnosticsLandOnHostLines(t *testing.T) {
	snap := NewServer().evaluate(embeddedModeSource)
	params := diagnosticsParams("file:///t.cm", snap)
	byLine := map[int]string{}
	for _, d := range params.Diagnostics {
		byLine[int(d.Range.Start.Line)] += d.Message
	}
	if !strings.Contains(byLine[9], `undefined variable "days"`) {
		t.Errorf("line 9 (weeks = days / 7): got %q, want undefined days", byLine[9])
	}
	if byLine[10] == "" {
		t.Errorf("line 10 (hello there): want the fence parse error, got none; all: %v", byLine)
	}
	if msg, ok := byLine[6]; ok {
		t.Errorf("line 6 (rent, prose in embedded mode) should be clean, got %q", msg)
	}
}
