package lsp

import (
	"strings"
	"testing"
)

// A flat doc with a ```cm fence: the fence content is calc, a prose line
// inside it is an error on its own host line, and names defined below the
// fence are not visible inside it.
const cmFenceSource = "days = 365\n\n```cm\nweeks = days / 7\nlater_use = later\nhello there\n```\n\nlater = 1\n"

func TestCMFence_DiagnosticsLandOnHostLines(t *testing.T) {
	snap := NewServer().evaluate(cmFenceSource)
	params := diagnosticsParams("file:///t.cm", snap)
	byLine := map[int]string{}
	for _, d := range params.Diagnostics {
		byLine[int(d.Range.Start.Line)] += d.Message
	}
	if !strings.Contains(byLine[4], `undefined variable "later"`) {
		t.Errorf("line 4 (later_use = later): got %q, want undefined later", byLine[4])
	}
	if !strings.Contains(byLine[5], "cm fence") {
		t.Errorf("line 5 (hello there): got %q, want the fence parse error", byLine[5])
	}
	if msg, ok := byLine[3]; ok {
		t.Errorf("line 3 (weeks = days / 7) should be clean, got %q", msg)
	}
}

func TestCMFence_ContentIsHighlightedAsCalc(t *testing.T) {
	prose := lineIsProse(NewServer().evaluate(cmFenceSource))
	for line, want := range map[int]bool{2: true, 3: false, 5: false, 6: true, 8: false} {
		if prose[line] != want {
			t.Errorf("line %d prose = %v, want %v", line, prose[line], want)
		}
	}
}
