package lsp

import (
	"encoding/json"
	"fmt"

	implDoc "github.com/CalcMark/go-calcmark/v2/impl/document"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

// currencyCaseActions offers to put a line's currency codes in capitals:
// all of them first, then each on its own when there are several. The
// finding is recognised by its data, because glsp drops a diagnostic's
// code when it decodes a request (see suggestionActions).
func currencyCaseActions(uri protocol.DocumentUri, diag protocol.Diagnostic) []protocol.CodeAction {
	if diag.Data == nil {
		return nil
	}
	raw, err := json.Marshal(diag.Data)
	if err != nil {
		return nil
	}
	var data implDoc.CurrencyCaseData
	if json.Unmarshal(raw, &data) != nil || data.CurrencyFix == "" {
		return nil
	}

	actions := []protocol.CodeAction{replaceAction(uri, diag, diag.Range, data.CurrencyFix, true)}
	if len(data.Codes) < 2 {
		return actions
	}
	for _, c := range data.Codes {
		start := diag.Range.Start
		rng := protocol.Range{
			Start: protocol.Position{Line: start.Line, Character: start.Character + protocol.UInteger(c.From)},
			End:   protocol.Position{Line: start.Line, Character: start.Character + protocol.UInteger(c.To)},
		}
		actions = append(actions, replaceAction(uri, diag, rng, c.Replacement, false))
	}
	return actions
}

// replaceAction is a quick fix that puts text in rng.
func replaceAction(uri protocol.DocumentUri, diag protocol.Diagnostic, rng protocol.Range, text string, preferred bool) protocol.CodeAction {
	kind := protocol.CodeActionKindQuickFix
	return protocol.CodeAction{
		Title:       fmt.Sprintf("Replace with '%s'", text),
		Kind:        &kind,
		Diagnostics: []protocol.Diagnostic{diag},
		IsPreferred: &preferred,
		Edit: &protocol.WorkspaceEdit{
			Changes: map[protocol.DocumentUri][]protocol.TextEdit{uri: {{Range: rng, NewText: text}}},
		},
	}
}
