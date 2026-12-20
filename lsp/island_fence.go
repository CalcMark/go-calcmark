package lsp

import (
	"encoding/json"
	"strings"

	"github.com/CalcMark/go-calcmark/v2/impl/embedded"
	specDoc "github.com/CalcMark/go-calcmark/v2/spec/document"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

// DiagIslandFence marks a cm fence that opens with its own frontmatter in
// an embedded document. Island fences still evaluate on their own when
// converted, but they are being retired: the quick fix moves their
// settings to the top frontmatter.
const DiagIslandFence = "island_fence"

// fixHoistIsland tags the island warning's data for its code action.
const fixHoistIsland = "hoist_island"

// islandFixData is the island warning's Diagnostic.Data payload. Line is
// the 1-based host line of the fence's opening ```.
type islandFixData struct {
	Fix  string `json:"fix"`
	Line int    `json:"line"`
}

// islandDiagnostics warns on every island fence of an embedded document.
// Freeform documents have no islands: there, a `---` inside a fence is an
// ordinary parse error.
// Complexity: O(lines).
func islandDiagnostics(source string, fm *specDoc.Frontmatter) []specDoc.Diagnostic {
	if fm == nil || fm.Mode != specDoc.ModeEmbedded {
		return nil
	}
	var out []specDoc.Diagnostic
	for _, line := range embedded.IslandFences(source) {
		out = append(out, specDoc.Diagnostic{
			Severity: "warning",
			Code:     DiagIslandFence,
			Message:  "Settings inside a fence are going away. Move them to the frontmatter at the top of the document, where they apply to every fence.",
			DocLine:  line,
			Data:     islandFixData{Fix: fixHoistIsland, Line: line},
		})
	}
	return out
}

// islandActions turns an island warning into an edit that rewrites the
// document with the island's settings hoisted (embedded.HoistIsland).
// It offers nothing when hoisting needs a choice, such as a key the top
// frontmatter already sets.
func islandActions(uri protocol.DocumentUri, source string, diag protocol.Diagnostic) []protocol.CodeAction {
	if diag.Data == nil {
		return nil
	}
	raw, err := json.Marshal(diag.Data)
	if err != nil {
		return nil
	}
	var data islandFixData
	if json.Unmarshal(raw, &data) != nil || data.Fix != fixHoistIsland {
		return nil
	}
	hoisted, ok := embedded.HoistIsland(source, data.Line)
	if !ok {
		return nil
	}
	lines := strings.Split(source, "\n")
	last := len(lines) - 1
	edit := protocol.TextEdit{
		Range: protocol.Range{
			Start: protocol.Position{Line: 0, Character: 0},
			End:   protocol.Position{Line: protocol.UInteger(last), Character: protocol.UInteger(len(lines[last]))},
		},
		NewText: hoisted,
	}
	kind := protocol.CodeActionKindQuickFix
	preferred := true
	return []protocol.CodeAction{{
		Title:       "Move fence settings to the top frontmatter",
		Kind:        &kind,
		Diagnostics: []protocol.Diagnostic{diag},
		IsPreferred: &preferred,
		Edit: &protocol.WorkspaceEdit{
			Changes: map[protocol.DocumentUri][]protocol.TextEdit{uri: {edit}},
		},
	}}
}
