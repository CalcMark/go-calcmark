package lsp

import (
	"encoding/json"
	"slices"
	"testing"

	implDoc "github.com/CalcMark/go-calcmark/v2/impl/document"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

// Editors offer every code at once first, then each code on its own when
// there are several (go-calcmark#243 C7).
func TestCurrencyCaseFixes(t *testing.T) {
	tests := []struct {
		line string
		want []string // the line after each fix, in the order offered
	}{
		{"32 gbp in usd", []string{"32 GBP in USD", "32 GBP in usd", "32 gbp in USD"}},
		{"total = £32 in usd", []string{"total = £32 in USD"}},
		{"32 gbp", []string{"32 GBP"}},
	}
	for _, tt := range tests {
		t.Run(tt.line, func(t *testing.T) {
			source := "---\nexchange:\n  GBP_USD: 1.25\n---\n" + tt.line + "\n"
			snap := NewServer().evaluate(source)

			var got []string
			for _, d := range snap.Diagnostics {
				if d.Code != implDoc.DiagCurrencyCase {
					continue
				}
				actions := currencyCaseActions("file:///a.cm", overTheWire(t, toLSPDiagnostic(d)))
				for i, a := range actions {
					if *a.Kind != protocol.CodeActionKindQuickFix || *a.IsPreferred != (i == 0) {
						t.Errorf("%q: kind %s, preferred %v", a.Title, *a.Kind, *a.IsPreferred)
					}
					edit := a.Edit.Changes["file:///a.cm"][0]
					runes := []rune(tt.line)
					got = append(got, string(runes[:edit.Range.Start.Character])+edit.NewText+string(runes[edit.Range.End.Character:]))
				}
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("fixes give %q, want %q", got, tt.want)
			}
		})
	}
}

// overTheWire is d as the server gets it back from a client, which is
// where glsp drops its code.
func overTheWire(t *testing.T, d protocol.Diagnostic) protocol.Diagnostic {
	t.Helper()
	raw, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	var back protocol.Diagnostic
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatal(err)
	}
	return back
}
