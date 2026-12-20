package lsp

import (
	"strings"
	"testing"

	protocol "github.com/tliron/glsp/protocol_3_16"
)

// Island fences (a cm fence with its own ---…--- frontmatter) are being
// retired. In an embedded document the editor warns on each one and offers
// to move its settings to the top frontmatter.

const islandSource = "---\ncalcmark:\n  mode: embedded\n---\n# Trip\n\n```cm\n---\nscale: 2\n---\nb = 5\n```\n"

func TestIsland_Warns(t *testing.T) {
	got := diagsWithCode(NewServer().evaluate(islandSource), DiagIslandFence)
	if len(got) != 1 || got[0].DocLine != 7 || !strings.EqualFold(got[0].Severity, "warning") {
		t.Fatalf("island diagnostics = %+v, want one warning on line 7", got)
	}
	if !strings.Contains(got[0].Message, "top") {
		t.Errorf("message should say where the settings go: %q", got[0].Message)
	}
}

func TestIsland_SettingsDoNotBreakTheSharedScope(t *testing.T) {
	snap := NewServer().evaluate(islandSource)
	for _, d := range snap.Diagnostics {
		if strings.EqualFold(d.Severity, "error") {
			t.Errorf("unexpected error: %+v", d)
		}
	}
}

func TestIsland_QuickFixHoistsSettings(t *testing.T) {
	s, uri := prepareServerDoc(t, islandSource)
	islands := diagsWithCode(s.getDocument(uri).getSnapshot(), DiagIslandFence)
	if len(islands) != 1 {
		t.Fatalf("island diagnostics = %+v", islands)
	}
	diag := toLSPDiagnostic(islands[0])
	diag.Code = nil // glsp drops the code when the client echoes it back
	result, err := s.textDocumentCodeAction(nil, &protocol.CodeActionParams{
		TextDocument: protocol.TextDocumentIdentifier{URI: uri},
		Context:      protocol.CodeActionContext{Diagnostics: []protocol.Diagnostic{diag}},
	})
	if err != nil {
		t.Fatal(err)
	}
	actions, _ := result.([]protocol.CodeAction)
	if len(actions) != 1 || actions[0].Edit == nil {
		t.Fatalf("actions = %+v, want one edit", actions)
	}
	edits := actions[0].Edit.Changes[uri]
	if len(edits) != 1 {
		t.Fatalf("edits = %+v", edits)
	}
	got := applyEdit(islandSource, edits[0])
	want := "---\ncalcmark:\n  mode: embedded\n  scale: 2\n---\n# Trip\n\n```cm\nb = 5\n```\n"
	if got != want {
		t.Errorf("after quick fix:\n%s\nwant\n%s", got, want)
	}
}

func TestIsland_FreeformDocsDoNotWarn(t *testing.T) {
	// Without calcmark.mode: embedded there are no islands: a fence line
	// that doesn't parse is an error, as it always was.
	src := "# Trip\n\n```cm\n---\nscale: 2\n---\nb = 5\n```\n"
	if got := diagsWithCode(NewServer().evaluate(src), DiagIslandFence); len(got) != 0 {
		t.Errorf("freeform island diagnostics = %+v", got)
	}
}
