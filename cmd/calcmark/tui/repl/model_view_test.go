package repl

import (
	"fmt"
	"strings"
	"testing"

	"github.com/CalcMark/go-calcmark/v2/cmd/calcmark/tui/shared"
)

func TestREPL_ViewHistoryCapAndErrorDisplay(t *testing.T) {
	m := New(nil)
	m.width = 80
	m.height = 24

	// Evaluate a valid expression and verify View() renders title + result.
	m = m.evaluateExpression("price = 100")
	view := m.View().Content
	if !strings.Contains(view, "CalcMark REPL") {
		t.Errorf("expected title in View(), got: %q", view)
	}
	if !strings.Contains(view, "price = 100") || !strings.Contains(view, "100") {
		t.Errorf("expected evaluated expression and result in View(), got: %q", view)
	}

	// Trigger an unknown command error and verify View() renders the error line.
	m, _ = m.handleCommand("notacommand")
	if m.err == nil {
		t.Fatal("expected error for unknown command")
	}
	errView := m.View().Content
	if !strings.Contains(errView, "unknown command: notacommand") {
		t.Errorf("expected error message in View(), got: %q", errView)
	}

	// Verify outputHistory is capped at maxOutputHistory and drops oldest entries.
	for i := range maxOutputHistory + 50 {
		m.appendOutputHistory(shared.HistoryEntry{
			Input:  fmt.Sprintf("expr_%d", i),
			Output: fmt.Sprintf("= %d", i),
		})
	}
	if len(m.outputHistory) != maxOutputHistory {
		t.Fatalf("len(outputHistory) = %d, want cap %d", len(m.outputHistory), maxOutputHistory)
	}
	if got := m.outputHistory[len(m.outputHistory)-1].Input; got != fmt.Sprintf("expr_%d", maxOutputHistory+49) {
		t.Errorf("newest outputHistory entry = %q, want expr_%d", got, maxOutputHistory+49)
	}

	// Verify command history is capped at maxCommandHistory without backing-array drift.
	for i := range maxCommandHistory + 25 {
		m.appendCommandHistory(fmt.Sprintf("cmd_%d", i))
	}
	if len(m.history) != maxCommandHistory {
		t.Fatalf("len(history) = %d, want cap %d", len(m.history), maxCommandHistory)
	}
	if got := m.history[0]; got != "cmd_25" {
		t.Errorf("oldest kept command history = %q, want cmd_25", got)
	}
}
