package lsp

import (
	"fmt"
	"strings"

	implDoc "github.com/CalcMark/go-calcmark/v2/impl/document"
	"github.com/CalcMark/go-calcmark/v2/spec/semantic"
	"github.com/tliron/glsp"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

// textDocumentCodeAction handles the textDocument/codeAction request.
func (s *Server) textDocumentCodeAction(_ *glsp.Context, params *protocol.CodeActionParams) (any, error) {
	ds := s.getDocument(params.TextDocument.URI)
	if ds == nil {
		return nil, nil
	}

	var actions []protocol.CodeAction
	for _, diag := range params.Context.Diagnostics {
		actions = append(actions, quickFixes(params.TextDocument.URI, diag)...)
		actions = append(actions, suggestionActions(params.TextDocument.URI, diag)...)
		actions = append(actions, currencyCaseActions(params.TextDocument.URI, diag)...)
		actions = append(actions, namespaceActions(params.TextDocument.URI, ds.getSource(), diag)...)
		actions = append(actions, islandActions(params.TextDocument.URI, ds.getSource(), diag)...)
	}

	if len(actions) == 0 {
		return nil, nil
	}
	return actions, nil
}

// quickFixCodes are the diagnostics whose message ends in a "did you mean"
// suggestion that can replace the diagnostic's range verbatim.
var quickFixCodes = map[string]bool{
	semantic.DiagUndefinedVariable:  true,
	semantic.DiagUndefinedGlobal:    true,
	semantic.DiagMissingFrontmatter: true,
	implDoc.DiagHyphenatedName:      true,
	implDoc.DiagUnitOnName:          true,
	implDoc.DiagLabelValue:          true,
}

// quickFixes returns one "Replace with" action per suggestion in diag's
// message. The diagnostic range must cover exactly the text to replace.
func quickFixes(uri protocol.DocumentUri, diag protocol.Diagnostic) []protocol.CodeAction {
	if !quickFixCodes[diagnosticCode(diag)] {
		return nil
	}
	suggestions := extractSuggestions(diag.Message)
	actions := make([]protocol.CodeAction, 0, len(suggestions))
	for _, suggestion := range suggestions {
		kind := protocol.CodeActionKindQuickFix
		isPreferred := len(suggestions) == 1
		edit := protocol.WorkspaceEdit{
			Changes: map[protocol.DocumentUri][]protocol.TextEdit{
				uri: {{Range: diag.Range, NewText: suggestion}},
			},
		}
		actions = append(actions, protocol.CodeAction{
			Title:       fmt.Sprintf("Replace with '%s'", suggestion),
			Kind:        &kind,
			Diagnostics: []protocol.Diagnostic{diag},
			IsPreferred: &isPreferred,
			Edit:        &edit,
		})
	}
	return actions
}

// quickFixData repeats a diagnostic's code in its data. glsp drops the code
// of a diagnostic an editor sends back with a codeAction request, and the
// data comes back whole.
type quickFixData struct {
	QuickFix string `json:"quickFix"`
}

// diagnosticCode extracts the code string from an LSP diagnostic.
func diagnosticCode(diag protocol.Diagnostic) string {
	if diag.Code == nil || diag.Code.Value == nil {
		switch data := diag.Data.(type) {
		case quickFixData:
			return data.QuickFix
		case map[string]any:
			code, _ := data["quickFix"].(string)
			return code
		}
		return ""
	}
	return fmt.Sprintf("%v", diag.Code.Value)
}

// extractSuggestions parses "did you mean" suggestions from a diagnostic message.
// Handles two formats:
//   - `— did you mean "bar"?` → ["bar"]
//   - `— did you mean one of: bar, baz?` → ["bar", "baz"]
func extractSuggestions(msg string) []string {
	// Single suggestion: `did you mean "suggestion"?`
	const singlePrefix = `did you mean "`
	if _, after, ok := strings.Cut(msg, singlePrefix); ok {
		if suggestion, _, ok := strings.Cut(after, `"`); ok {
			return []string{suggestion}
		}
	}

	// Multiple suggestions: `did you mean one of: a, b, c?`
	const multiPrefix = `did you mean one of: `
	if _, after, ok := strings.Cut(msg, multiPrefix); ok {
		after = strings.TrimSuffix(after, "?")
		parts := strings.Split(after, ", ")
		var result []string
		for _, p := range parts {
			p = strings.TrimSpace(p)
			if p != "" {
				result = append(result, p)
			}
		}
		return result
	}

	return nil
}
