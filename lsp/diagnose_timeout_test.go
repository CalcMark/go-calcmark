package lsp

import (
	"context"
	"testing"
)

// Looking for a better way to write each division evaluates it several times,
// which used to go on after the limit: a check allowed 1 second took 7.
func TestSuggestionsStopAtTheTimeLimit(t *testing.T) {
	snap := NewServer().evaluateAs(t.Context(), "spent = 32\nbudget = 400\nspent / budget\n", -1, "")
	if got := collectSuggestions(t.Context(), snap); len(got) == 0 {
		t.Fatal("no suggestion for spent / budget")
	}
	ended, cancel := context.WithCancel(t.Context())
	cancel()
	if got := collectSuggestions(ended, snap); len(got) != 0 {
		t.Errorf("%d suggestions after the limit", len(got))
	}
}
