package lsp

import (
	"encoding/json"

	implDoc "github.com/CalcMark/go-calcmark/v2/impl/document"
	specDoc "github.com/CalcMark/go-calcmark/v2/spec/document"
)

// Diagnose evaluates source once and returns what the language server would
// publish for it. mode is ModeEmbedded for a markdown file; "" reads
// calcmark.mode from the source.
func Diagnose(source string, mode specDoc.Mode) []specDoc.Diagnostic {
	return NewServer().evaluateAs(source, -1, mode).Diagnostics
}

// SuggestedFix returns the text that replaces d's range to fix it, when the
// diagnostic suggests exactly one.
func SuggestedFix(d specDoc.Diagnostic) (string, bool) {
	if d.Data != nil {
		raw, err := json.Marshal(d.Data)
		var data implDoc.CurrencyCaseData
		if err == nil && json.Unmarshal(raw, &data) == nil && data.CurrencyFix != "" {
			return data.CurrencyFix, true
		}
	}
	if !quickFixCodes[d.Code] {
		return "", false
	}
	suggestions := extractSuggestions(d.Message)
	if len(suggestions) != 1 {
		return "", false
	}
	return suggestions[0], true
}
