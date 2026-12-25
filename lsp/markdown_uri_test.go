package lsp

import (
	"context"
	"testing"
)

// A .md file is always embedded (spec: embedded and freeform modes), with
// or without calcmark.mode, so an editor opening README.md gets fences-only
// analysis. The mode comes from the document's URI.
const markdownNoKeySource = "# Budget\n\nrent = 40 * 25\n\n```cm\nweeks = 52\n```\n"

func TestModeForURI(t *testing.T) {
	cases := map[string]bool{
		"file:///notes/budget.md":       true,
		"file:///notes/budget.MARKDOWN": true,
		"file:///notes/budget.cm":       false,
		"untitled:Untitled-1":           false,
	}
	for uri, embedded := range cases {
		if got := modeForURI(uri) != ""; got != embedded {
			t.Errorf("%s: embedded = %v, want %v", uri, got, embedded)
		}
	}
}

func TestMarkdownURI_BareCalcLineIsProse(t *testing.T) {
	snap := NewServer().evaluateAs(context.Background(), markdownNoKeySource, -1, modeForURI("file:///b.md"))
	prose := lineIsProse(snap)
	for line, want := range map[int]bool{2: true, 5: false} {
		if got, ok := prose[line]; !ok || got != want {
			t.Errorf("line %d prose = %v (known %v), want %v", line, got, ok, want)
		}
	}
}

func TestCmURI_WithoutKeyStaysFreeform(t *testing.T) {
	prose := lineIsProse(NewServer().evaluateAs(context.Background(), markdownNoKeySource, -1, modeForURI("file:///b.cm")))
	if got, ok := prose[2]; !ok || got {
		t.Errorf("line 2 in a .cm should be calc, prose = %v (known %v)", got, ok)
	}
}
