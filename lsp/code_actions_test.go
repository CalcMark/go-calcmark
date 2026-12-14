package lsp

import (
	"testing"

	protocol "github.com/tliron/glsp/protocol_3_16"
)

// --- extractSuggestions tests ---

func TestExtractSuggestions(t *testing.T) {
	tests := []struct {
		name string
		msg  string
		want []string
	}{
		{
			"single suggestion",
			`undefined variable "pric" — did you mean "price"?`,
			[]string{"price"},
		},
		{
			"multiple suggestions",
			`undefined variable "pric" — did you mean one of: price, premium, priority?`,
			[]string{"price", "premium", "priority"},
		},
		{
			"bare global name suggests @globals prefix",
			`undefined variable "goal" — did you mean "@globals.goal"?`,
			[]string{"@globals.goal"},
		},
		{
			"no suggestions",
			`undefined variable "unknown_var"`,
			nil,
		},
		{
			"empty message",
			"",
			nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := extractSuggestions(tt.msg)
			if len(got) != len(tt.want) {
				t.Fatalf("extractSuggestions(%q) = %v, want %v", tt.msg, got, tt.want)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("suggestion[%d] = %q, want %q", i, got[i], tt.want[i])
				}
			}
		})
	}
}

// --- diagnosticCode tests ---

func TestDiagnosticCode(t *testing.T) {
	t.Run("nil code", func(t *testing.T) {
		diag := protocol.Diagnostic{Code: nil}
		if got := diagnosticCode(diag); got != "" {
			t.Errorf("got %q, want empty", got)
		}
	})

	t.Run("string code", func(t *testing.T) {
		diag := protocol.Diagnostic{
			Code: &protocol.IntegerOrString{Value: "undefined_variable"},
		}
		if got := diagnosticCode(diag); got != "undefined_variable" {
			t.Errorf("got %q, want 'undefined_variable'", got)
		}
	})
}

// --- Integration test: code actions from real evaluation ---

func TestCodeAction_UndefinedVariableWithSuggestion(t *testing.T) {
	s := NewServer()
	snap := s.evaluate("price = 100\ntotal = pric * 2")

	// Find the undefined_variable diagnostic
	var undefinedDiag *protocol.Diagnostic
	for _, d := range snap.Diagnostics {
		if d.Code == "undefined_variable" {
			lspDiag := toLSPDiagnostic(d)
			undefinedDiag = &lspDiag
			break
		}
	}

	if undefinedDiag == nil {
		t.Fatal("expected undefined_variable diagnostic for 'pric'")
	}

	// Verify the diagnostic message contains a suggestion
	suggestions := extractSuggestions(undefinedDiag.Message)
	if len(suggestions) == 0 {
		t.Fatalf("expected suggestion in message: %q", undefinedDiag.Message)
	}
	if suggestions[0] != "price" {
		t.Errorf("expected suggestion 'price', got %q", suggestions[0])
	}

	// Verify the diagnostic range has precise position (not the whole line)
	if undefinedDiag.Range.Start.Character == 0 && undefinedDiag.Range.End.Character == 1000 {
		t.Error("expected precise range from AST, got full-line fallback")
	}
}

func TestCodeAction_NoDiagnosticNoAction(t *testing.T) {
	// No undefined variable → no code actions
	s := NewServer()
	snap := s.evaluate("price = 100\ntotal = price * 2")

	for _, d := range snap.Diagnostics {
		if d.Code == "undefined_variable" {
			t.Fatal("did not expect undefined_variable diagnostic")
		}
	}
}

// `days_in-year = …` is prose to the detector, so without a diagnostic the
// user sees nothing. The server must warn on the name and offer a one-click
// rename to the underscore spelling.
func TestCodeAction_HyphenatedNameOffersUnderscoreRename(t *testing.T) {
	s := NewServer()
	snap := s.evaluate("days_in-year = 1 year in days")

	var diag *protocol.Diagnostic
	for _, d := range snap.Diagnostics {
		if d.Code == "hyphenated_name" {
			lspDiag := toLSPDiagnostic(d)
			diag = &lspDiag
		}
	}
	if diag == nil {
		t.Fatalf("expected hyphenated_name diagnostic, got %+v", snap.Diagnostics)
	}
	if diag.Range.Start.Character != 0 || diag.Range.End.Character != 12 {
		t.Errorf("range = %d..%d, want 0..12 (just the name)", diag.Range.Start.Character, diag.Range.End.Character)
	}

	const uri = "file:///year.cm"
	actions := quickFixes(uri, *diag)
	if len(actions) != 1 {
		t.Fatalf("expected 1 quick fix, got %d", len(actions))
	}
	edits := actions[0].Edit.Changes[uri]
	if len(edits) != 1 || edits[0].NewText != "days_in_year" || edits[0].Range != diag.Range {
		t.Errorf("edit = %+v, want days_in_year over the name range", edits)
	}
	if actions[0].IsPreferred == nil || !*actions[0].IsPreferred {
		t.Error("a single suggestion should be the preferred fix")
	}
}

// "n days" with n a plain number is prose. The server warns on "n days"
// and offers to rewrite it as "n * 1 days".
func TestCodeAction_UnitOnPlainNameOffersMultiply(t *testing.T) {
	s := NewServer()
	snap := s.evaluate("n = 30 / 2\n\nn days")

	var diag *protocol.Diagnostic
	for _, d := range snap.Diagnostics {
		if d.Code == "unit_on_name" {
			lspDiag := toLSPDiagnostic(d)
			diag = &lspDiag
		}
	}
	if diag == nil {
		t.Fatalf("expected unit_on_name diagnostic, got %+v", snap.Diagnostics)
	}
	if diag.Range.Start.Line != 2 || diag.Range.Start.Character != 0 || diag.Range.End.Character != 6 {
		t.Errorf("range = %+v, want line 2, 0..6", diag.Range)
	}

	const uri = "file:///stay.cm"
	actions := quickFixes(uri, *diag)
	if len(actions) != 1 {
		t.Fatalf("expected 1 quick fix, got %d", len(actions))
	}
	edits := actions[0].Edit.Changes[uri]
	if len(edits) != 1 || edits[0].NewText != "n * 1 days" || edits[0].Range != diag.Range {
		t.Errorf("edit = %+v, want n * 1 days over n days", edits)
	}
}

// "Rent: $1,200" is a note. The server warns on the whole label and amount
// and offers to rewrite it as "Rent = $1,200".
func TestCodeAction_LabelValueOffersAssignment(t *testing.T) {
	s := NewServer()
	snap := s.evaluate("# Budget\n\nRent: $1,200")

	var diag *protocol.Diagnostic
	for _, d := range snap.Diagnostics {
		if d.Code == "label_value" {
			lspDiag := toLSPDiagnostic(d)
			diag = &lspDiag
		}
	}
	if diag == nil {
		t.Fatalf("expected label_value diagnostic, got %+v", snap.Diagnostics)
	}
	if diag.Range.Start.Character != 0 || diag.Range.End.Character != 12 {
		t.Errorf("range = %d..%d, want 0..12", diag.Range.Start.Character, diag.Range.End.Character)
	}

	const uri = "file:///budget.cm"
	actions := quickFixes(uri, *diag)
	if len(actions) != 1 {
		t.Fatalf("expected 1 quick fix, got %d", len(actions))
	}
	edits := actions[0].Edit.Changes[uri]
	if len(edits) != 1 || edits[0].NewText != "Rent = $1,200" || edits[0].Range != diag.Range {
		t.Errorf("edit = %+v, want Rent = $1,200 over the line", edits)
	}
}
