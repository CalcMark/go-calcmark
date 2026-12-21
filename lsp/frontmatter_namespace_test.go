package lsp

import (
	"slices"
	"strings"
	"testing"

	specDoc "github.com/CalcMark/go-calcmark/v2/spec/document"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

// Frontmatter tooling inside the `calcmark:` namespace: CalcMark keys are
// offered, hovered and validated where they now live, one level in.

func pos(line, char int) protocol.Position {
	return protocol.Position{Line: protocol.UInteger(line), Character: protocol.UInteger(char)}
}

func TestNamespace_TopLevelKeyCompletionOffersOnlyTheNamespace(t *testing.T) {
	items := buildFrontmatterCompletions("---\ntitle: x\n\n---\n", pos(2, 0))
	if got := itemLabelList(items); !slices.Equal(got, []string{specDoc.NamespaceKey}) {
		t.Errorf("top-level completions = %v, want [calcmark]", got)
	}
}

func TestNamespace_KeyCompletionInsideTheNamespace(t *testing.T) {
	src := "---\ncalcmark:\n  globals:\n    a: 1\n  \n---\n"
	items := buildFrontmatterCompletions(src, pos(4, 2))
	got := itemLabelList(items)
	if len(got) != len(specDoc.Registry)-1 {
		t.Fatalf("completions = %v, want every registered key but globals", got)
	}
	if !slices.Contains(got, "mode") || slices.Contains(got, "globals") {
		t.Errorf("completions = %v, want mode and not globals among them", got)
	}
}

func TestNamespace_EnumValueCompletionInsideTheNamespace(t *testing.T) {
	src := "---\ncalcmark:\n  mode: \n---\n"
	got := itemLabelList(buildFrontmatterCompletions(src, pos(2, 8)))
	if !slices.Equal(got, []string{"embedded", "freeform"}) {
		t.Errorf("mode value completions = %v", got)
	}
	src = "---\ncalcmark:\n  convert_to: \n---\n"
	got = itemLabelList(buildFrontmatterCompletions(src, pos(2, 14)))
	if !slices.Equal(got, []string{"imperial", "si"}) {
		t.Errorf("convert_to value completions = %v", got)
	}
}

func TestNamespace_ValuesOfNestedMapsComeFromTheirKey(t *testing.T) {
	src := "---\ncalcmark:\n  globals:\n    rate: 0.1\n---\n"
	ctx := ClassifyCursor(mustRegion(t, src), pos(3, 6))
	if ctx.Position != CursorValue || ctx.Key != "globals" || !ctx.Namespaced {
		t.Errorf("ctx = %+v, want value of namespaced globals", ctx)
	}
}

func TestNamespace_LegacyTopLevelValueCompletionStillWorks(t *testing.T) {
	got := itemLabelList(buildFrontmatterCompletions("---\nconvert_to: \n---\n", pos(1, 12)))
	if !slices.Equal(got, []string{"imperial", "si"}) {
		t.Errorf("legacy convert_to completions = %v", got)
	}
}

func TestNamespace_TopLevelModeIsNotCalcMarks(t *testing.T) {
	src := "---\nmode: draft\n---\n"
	if h := buildFrontmatterHover(src, pos(1, 1)); h != nil {
		t.Errorf("hover on top-level mode = %+v, want none (another tool's key)", h)
	}
	if items := buildFrontmatterCompletions(src, pos(1, 6)); items != nil {
		t.Errorf("value completions on top-level mode = %v, want none", itemLabelList(items))
	}
}

func TestNamespace_HoverInsideTheNamespace(t *testing.T) {
	src := "---\ncalcmark:\n  globals:\n    rate: 0.1\n---\n"
	h := buildFrontmatterHover(src, pos(2, 3))
	if h == nil || !strings.Contains(h.Contents.(protocol.MarkupContent).Value, "**globals**") {
		t.Fatalf("hover on nested globals = %+v", h)
	}
	h = buildFrontmatterHover(src, pos(1, 2))
	if h == nil || !strings.Contains(h.Contents.(protocol.MarkupContent).Value, "**calcmark**") {
		t.Fatalf("hover on calcmark = %+v", h)
	}
}

func mustRegion(t *testing.T, src string) FrontmatterRegion {
	t.Helper()
	region, ok := DetectRegion(src)
	if !ok {
		t.Fatalf("no frontmatter region in %q", src)
	}
	return region
}

func diagsWithCode(snap *DocumentSnapshot, code string) []specDoc.Diagnostic {
	var out []specDoc.Diagnostic
	for _, d := range snap.Diagnostics {
		if d.Code == code {
			out = append(out, d)
		}
	}
	return out
}

func TestNamespace_LegacyKeysGetAHintOnTheirLine(t *testing.T) {
	snap := NewServer().evaluate("---\ntitle: x\nglobals:\n  a: 1\n---\nb = @globals.a\n")
	got := diagsWithCode(snap, DiagFrontmatterLegacyKey)
	if len(got) != 1 {
		t.Fatalf("legacy-key diagnostics = %+v, want 1", got)
	}
	d := got[0]
	if d.DocLine != 3 || !strings.EqualFold(d.Severity, "hint") || !strings.Contains(d.Message, "calcmark:") {
		t.Errorf("diagnostic = %+v, want a hint on line 3 that mentions calcmark:", d)
	}
}

func TestNamespace_NamespacedFrontmatterHasNoLegacyHint(t *testing.T) {
	snap := NewServer().evaluate("---\ncalcmark:\n  globals:\n    a: 1\n---\nb = @globals.a\n")
	if got := diagsWithCode(snap, DiagFrontmatterLegacyKey); len(got) != 0 {
		t.Errorf("unexpected legacy-key diagnostics: %+v", got)
	}
}

func TestNamespace_UnknownKeyUnderCalcmarkWarns(t *testing.T) {
	snap := NewServer().evaluate("---\ncalcmark:\n  globls:\n    a: 1\n---\nx = 1\n")
	got := diagsWithCode(snap, DiagFrontmatterUnknownKey)
	if len(got) != 1 || got[0].DocLine != 3 || !strings.Contains(got[0].Message, "globls") {
		t.Errorf("unknown-key diagnostics = %+v, want one warning on line 3 naming globls", got)
	}
}

func TestNamespace_QuickFixMovesLegacyKeys(t *testing.T) {
	src := "---\ntitle: x\nglobals:\n  a: 1\n---\nb = @globals.a\n"
	s, uri := prepareServerDoc(t, src)
	legacy := diagsWithCode(s.getDocument(uri).getSnapshot(), DiagFrontmatterLegacyKey)
	if len(legacy) != 1 {
		t.Fatalf("legacy diagnostics = %+v", legacy)
	}
	diag := toLSPDiagnostic(legacy[0])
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
	got := applyEdit(src, edits[0])
	want := "---\ntitle: x\ncalcmark:\n  globals:\n    a: 1\n---\nb = @globals.a\n"
	if got != want {
		t.Errorf("after quick fix:\n%s\nwant\n%s", got, want)
	}
}

// applyEdit applies one whole-line-range TextEdit to src.
func applyEdit(src string, e protocol.TextEdit) string {
	lines := strings.SplitAfter(src, "\n")
	offset := func(p protocol.Position) int {
		n := 0
		for i := 0; i < int(p.Line) && i < len(lines); i++ {
			n += len(lines[i])
		}
		return n + int(p.Character)
	}
	return src[:offset(e.Range.Start)] + e.NewText + src[offset(e.Range.End):]
}

func TestNamespace_OutlineListsCalcMarkKeysOnly(t *testing.T) {
	fm, _, err := specDoc.ParseFrontmatter("---\nmode: draft\ncalcmark:\n  globals:\n    a: 1\nscale: 2\n---\n")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, sym := range buildFrontmatterSymbols(*fm) {
		names = append(names, sym.Name)
	}
	if !slices.Equal(names, []string{"globals", "scale"}) {
		t.Errorf("outline = %v, want [globals scale] (top-level mode is another tool's)", names)
	}
}
