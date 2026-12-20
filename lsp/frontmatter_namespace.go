package lsp

import (
	"encoding/json"
	"fmt"
	"strings"

	specDoc "github.com/CalcMark/go-calcmark/v2/spec/document"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

const (
	// DiagFrontmatterLegacyKey marks a CalcMark key written at the top level
	// of the frontmatter instead of under `calcmark:`. It still works; the
	// quick fix moves it.
	DiagFrontmatterLegacyKey = "frontmatter_legacy_key"
	// DiagFrontmatterUnknownKey marks a key under `calcmark:` that CalcMark
	// doesn't know, usually a typo.
	DiagFrontmatterUnknownKey = "frontmatter_unknown_key"

	// fixMoveToNamespace tags the legacy-key hint's data so the code action
	// can find it: glsp drops a diagnostic's code when the client echoes it.
	fixMoveToNamespace = "move_to_calcmark_namespace"
)

// namespaceFixData is the legacy-key hint's Diagnostic.Data payload.
type namespaceFixData struct {
	Fix string `json:"fix"`
}

// frontmatterNamespaceDiagnostics reports legacy top-level CalcMark keys
// (a hint, with a quick fix) and unknown keys under `calcmark:` (a warning).
// Complexity: O(legacy + unknown keys).
func frontmatterNamespaceDiagnostics(fm *specDoc.Frontmatter) []specDoc.Diagnostic {
	if fm == nil {
		return nil
	}
	var out []specDoc.Diagnostic
	for _, key := range fm.LegacyKeys {
		out = append(out, keyDiagnostic(fm, key, specDoc.Diagnostic{
			Severity: "hint",
			Code:     DiagFrontmatterLegacyKey,
			Message:  fmt.Sprintf("%s belongs under %s: — move it there", key, specDoc.NamespaceKey),
			Data:     namespaceFixData{Fix: fixMoveToNamespace},
		}))
	}
	for _, key := range fm.UnknownKeys {
		out = append(out, keyDiagnostic(fm, key, specDoc.Diagnostic{
			Severity: "warning",
			Code:     DiagFrontmatterUnknownKey,
			Message:  fmt.Sprintf("%q is not a CalcMark setting, so it is ignored", key),
		}))
	}
	return out
}

// keyDiagnostic anchors d on key's line, or on the frontmatter's first line
// when the key's position isn't known (unknown keys have no recorded range).
func keyDiagnostic(fm *specDoc.Frontmatter, key string, d specDoc.Diagnostic) specDoc.Diagnostic {
	d.DocLine = 1
	if r, ok := fm.KeyRanges[key]; ok {
		d.DocLine = r.Start.Line
		d.Column = r.Start.Column
		d.EndColumn = r.Start.Column + len(key)
	}
	return d
}

// namespaceActions turns a legacy-key hint into an edit that moves every
// legacy key under `calcmark:` (specDoc.MoveLegacyKeys), replacing the
// frontmatter block.
func namespaceActions(uri protocol.DocumentUri, source string, diag protocol.Diagnostic) []protocol.CodeAction {
	if diag.Data == nil {
		return nil
	}
	raw, err := json.Marshal(diag.Data)
	if err != nil {
		return nil
	}
	var data namespaceFixData
	if json.Unmarshal(raw, &data) != nil || data.Fix != fixMoveToNamespace {
		return nil
	}
	moved, ok := specDoc.MoveLegacyKeys(source)
	if !ok {
		return nil
	}
	oldEnd := closingFenceLine(source)
	newEnd := closingFenceLine(moved)
	newLines := strings.SplitAfter(moved, "\n")
	edit := protocol.TextEdit{
		Range: protocol.Range{
			Start: protocol.Position{Line: 0, Character: 0},
			End:   protocol.Position{Line: protocol.UInteger(oldEnd + 1), Character: 0},
		},
		NewText: strings.Join(newLines[:newEnd+1], ""),
	}
	kind := protocol.CodeActionKindQuickFix
	preferred := true
	return []protocol.CodeAction{{
		Title:       "Move CalcMark settings under " + specDoc.NamespaceKey + ":",
		Kind:        &kind,
		Diagnostics: []protocol.Diagnostic{diag},
		IsPreferred: &preferred,
		Edit: &protocol.WorkspaceEdit{
			Changes: map[protocol.DocumentUri][]protocol.TextEdit{uri: {edit}},
		},
	}}
}

// closingFenceLine returns the 0-based line of the frontmatter's closing
// `---`. Callers only use it on sources whose frontmatter parsed.
func closingFenceLine(source string) int {
	lines := strings.Split(source, "\n")
	for i := 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "---" {
			return i
		}
	}
	return len(lines) - 1
}
