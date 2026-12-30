package lsp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/CalcMark/go-calcmark/v2/format/display"
	implDoc "github.com/CalcMark/go-calcmark/v2/impl/document"
	"github.com/CalcMark/go-calcmark/v2/impl/intent"
	specDoc "github.com/CalcMark/go-calcmark/v2/spec/document"
	"github.com/CalcMark/go-calcmark/v2/spec/types"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

// DiagSuggestion marks a hint that proposes a clearer way to write a
// calc line that already works, such as "a as % of b" for "a / b".
// It is not a problem: editors show it quietly and never as an error.
const DiagSuggestion = "suggestion"

// SuggestionData is the diagnostic's data: what to put in the
// diagnostic's range, and what the line will then show.
type SuggestionData struct {
	Rule        string `json:"rule"`
	Title       string `json:"title"`
	Replacement string `json:"replacement"`
	Result      string `json:"result"`
}

// collectSuggestions finds suggestions for the evaluated calc lines of
// snap. A line with an error, or with no value, gets none.
func collectSuggestions(ctx context.Context, snap *DocumentSnapshot) []specDoc.Diagnostic {
	if snap.Document == nil || snap.Evaluator == nil {
		return nil
	}
	eval := func(expr string) (types.Type, error) {
		return snap.Evaluator.EvalExpression(snap.Document, expr)
	}
	var out []specDoc.Diagnostic
	for _, node := range snap.Document.GetBlocks() {
		cb, ok := node.Block.(*specDoc.CalcBlock)
		if !ok {
			continue
		}
		erroredLines := map[int]bool{}
		for _, d := range cb.Diagnostics() {
			if strings.EqualFold(d.Severity, "error") {
				erroredLines[d.Line] = true
			}
		}
		lineOff := implDoc.BlockLineOffset(snap.Document, node.ID)
		for i, line := range cb.Source() {
			if ctx.Err() != nil {
				return out
			}
			if erroredLines[i+1] {
				continue
			}
			s, ok := intent.Find(line, eval)
			if !ok {
				continue
			}
			out = append(out, suggestionDiagnostic(node.ID, i+1, lineOff, s))
		}
	}
	return out
}

// suggestionDiagnostic is the hint for suggestion s on block line line
// (1-indexed), whose block starts lineOff lines into the document.
func suggestionDiagnostic(blockID string, line, lineOff int, s intent.Suggestion) specDoc.Diagnostic {
	result := display.Format(s.Result)
	return specDoc.Diagnostic{
		BlockID:   blockID,
		Severity:  "hint",
		Code:      DiagSuggestion,
		Message:   fmt.Sprintf("%s %s → %s", s.Title, s.Text, result),
		Line:      line,
		Column:    s.StartColumn(),
		EndColumn: s.EndColumn(),
		DocLine:   line + lineOff,
		EndLine:   line + lineOff,
		Data: SuggestionData{
			Rule:        s.Rule,
			Title:       s.Title,
			Replacement: s.Text,
			Result:      result,
		},
	}
}

// suggestionActions turns a suggestion hint, as the client echoes it
// back, into a rewrite of its range. glsp drops a diagnostic's code when
// it decodes a request (IntegerOrString.UnmarshalJSON has a value
// receiver), so a hint with no code is recognised by its data.
func suggestionActions(uri protocol.DocumentUri, diag protocol.Diagnostic) []protocol.CodeAction {
	code := diagnosticCode(diag)
	if (code != DiagSuggestion && code != "") || diag.Data == nil {
		return nil
	}
	raw, err := json.Marshal(diag.Data)
	if err != nil {
		return nil
	}
	var data SuggestionData
	if err := json.Unmarshal(raw, &data); err != nil || data.Rule == "" || data.Replacement == "" {
		return nil
	}
	kind := protocol.CodeActionKindRefactorRewrite
	edit := protocol.WorkspaceEdit{
		Changes: map[protocol.DocumentUri][]protocol.TextEdit{
			uri: {{Range: diag.Range, NewText: data.Replacement}},
		},
	}
	return []protocol.CodeAction{{
		Title:       fmt.Sprintf("%s Use %s", data.Title, data.Replacement),
		Kind:        &kind,
		Diagnostics: []protocol.Diagnostic{diag},
		Edit:        &edit,
	}}
}
