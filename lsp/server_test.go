package lsp

import (
	"context"
	"strings"
	"testing"

	"github.com/CalcMark/go-calcmark/v2/spec/ast"
	specDoc "github.com/CalcMark/go-calcmark/v2/spec/document"
	"github.com/CalcMark/go-calcmark/v2/spec/features"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

// --- Position conversion tests ---

func TestToLSPPosition(t *testing.T) {
	tests := []struct {
		name string
		pos  ast.Position
		want protocol.Position
	}{
		{
			name: "standard 1-indexed to 0-indexed",
			pos:  ast.Position{Line: 1, Column: 1},
			want: protocol.Position{Line: 0, Character: 0},
		},
		{
			name: "multi-line multi-column",
			pos:  ast.Position{Line: 5, Column: 10},
			want: protocol.Position{Line: 4, Character: 9},
		},
		{
			name: "zero values clamp to 0",
			pos:  ast.Position{Line: 0, Column: 0},
			want: protocol.Position{Line: 0, Character: 0},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ToLSPPosition(tt.pos)
			if got.Line != tt.want.Line || got.Character != tt.want.Character {
				t.Errorf("ToLSPPosition(%+v) = %+v, want %+v", tt.pos, got, tt.want)
			}
		})
	}
}

func TestToLSPRange(t *testing.T) {
	t.Run("nil range returns zero range", func(t *testing.T) {
		got := ToLSPRange(nil)
		if got.Start.Line != 0 || got.End.Line != 0 {
			t.Errorf("ToLSPRange(nil) = %+v, want zero range", got)
		}
	})

	t.Run("valid range converts correctly", func(t *testing.T) {
		r := &ast.Range{
			Start: ast.Position{Line: 1, Column: 5},
			End:   ast.Position{Line: 1, Column: 10},
		}
		got := ToLSPRange(r)
		if got.Start.Line != 0 || got.Start.Character != 4 || got.End.Character != 9 {
			t.Errorf("ToLSPRange(%+v) = %+v", r, got)
		}
	})
}

// --- Evaluate tests ---

func TestEvaluate_SimpleAssignment(t *testing.T) {
	s := NewServer()
	snap := s.evaluate("a = 1 + 1")

	if snap.Document == nil {
		t.Fatal("expected document to be parsed")
	}
	if snap.Evaluator == nil {
		t.Fatal("expected evaluator to be present")
	}
	if len(snap.Diagnostics) != 0 {
		t.Errorf("expected no diagnostics, got %d: %v", len(snap.Diagnostics), snap.Diagnostics)
	}
}

func TestEvaluate_DivisionByZero(t *testing.T) {
	s := NewServer()
	snap := s.evaluate("a = 1 / 0")

	if len(snap.Diagnostics) == 0 {
		t.Fatal("expected at least one diagnostic for division by zero")
	}

	// The diagnostic may come as "division_by_zero" or "eval_error" depending
	// on whether it's caught by the semantic checker or the runtime.
	found := false
	for _, d := range snap.Diagnostics {
		if strings.Contains(strings.ToLower(d.Message), "division by zero") {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected diagnostic mentioning division by zero, got: %v", snap.Diagnostics)
	}
}

func TestEvaluate_UndefinedVariable(t *testing.T) {
	s := NewServer()
	snap := s.evaluate("b = unknown_var * 2")

	found := false
	for _, d := range snap.Diagnostics {
		if d.Code == "undefined_variable" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected undefined_variable diagnostic, got: %v", snap.Diagnostics)
	}
}

func TestEvaluate_PanicRecovery(t *testing.T) {
	// The evaluate function should never panic — verify the recover() works.
	// We can't easily trigger a panic from normal input, but we can verify
	// the structure handles edge cases without crashing.
	s := NewServer()

	// Empty input should not panic
	snap := s.evaluate("")
	if snap == nil {
		t.Fatal("expected non-nil snapshot for empty input")
	}
}

func TestEvaluate_DocumentSizeLimit(t *testing.T) {
	// Documents over 1MB should be rejected at the didOpen level.
	// The evaluate function itself doesn't enforce the limit — that's
	// in the didOpen handler. But we verify large docs can be evaluated
	// without hanging (timeout protects us).
	s := NewServer()
	// 1000 lines is large but not over the limit
	lines := make([]string, 1000)
	for i := range lines {
		lines[i] = "x = 1"
	}
	snap := s.evaluate(strings.Join(lines, "\n"))
	if snap == nil {
		t.Fatal("expected non-nil snapshot")
	}
}

func TestEvaluate_ProducesHTML(t *testing.T) {
	s := NewServer()
	snap := s.evaluate("a = 1 + 1")
	snap.HTML = s.renderHTML(snap)

	if snap.HTML == "" {
		t.Fatal("expected non-empty HTML")
	}
	if !strings.Contains(snap.HTML, "calc-block") {
		t.Error("expected HTML to contain 'calc-block'")
	}
	if !strings.Contains(snap.HTML, "data-source-line") {
		t.Error("expected HTML to contain 'data-source-line'")
	}
}

// --- Diagnostic mapping tests ---

func TestToLSPSeverity(t *testing.T) {
	tests := []struct {
		input string
		want  protocol.DiagnosticSeverity
	}{
		{"Error", protocol.DiagnosticSeverityError},
		{"error", protocol.DiagnosticSeverityError},
		{"Warning", protocol.DiagnosticSeverityWarning},
		{"warning", protocol.DiagnosticSeverityWarning},
		{"Hint", protocol.DiagnosticSeverityHint},
		{"hint", protocol.DiagnosticSeverityHint},
		{"unknown", protocol.DiagnosticSeverityInformation},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := toLSPSeverity(tt.input)
			if got != tt.want {
				t.Errorf("toLSPSeverity(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

// --- Completion helper tests ---

func TestExtractPrefix(t *testing.T) {
	tests := []struct {
		name     string
		lineText string
		col      int
		want     string
	}{
		{"empty line", "", 0, ""},
		{"start of identifier", "abc = 1", 3, "abc"},
		{"mid identifier", "price = 100", 3, "pri"},
		{"after operator", "a = b", 5, "b"},
		{"after space", "a = ", 4, ""},
		{"col beyond line", "abc", 10, "abc"},
		// Directive prefixes
		{"@s directive prefix", "a = @s", 6, "@s"},
		{"@scale full", "@scale", 6, "@scale"},
		{"@globals.tax_rate", "@globals.tax_rate", 17, "@globals.tax_rate"},
		{"@globals. two-stage", "@globals.", 9, "@globals."},
		{"email@example not directive", "email@example", 13, "example"},
		{"space then @s", "a + @s", 6, "@s"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := features.ExtractPrefix(tt.lineText, tt.col)
			if got != tt.want {
				t.Errorf("features.ExtractPrefix(%q, %d) = %q, want %q", tt.lineText, tt.col, got, tt.want)
			}
		})
	}
}

func TestIsMarkdownLine(t *testing.T) {
	tests := []struct {
		line string
		want bool
	}{
		{"# Heading", true},
		{"## Sub heading", true},
		{"> Blockquote", true},
		{"- List item", true},
		{"* Bold list", true},
		{"a = 1 + 1", false},
		{"price = 100 USD", false},
		{"avg(1, 2, 3)", false},
		{"", true},
		{"   ", true},
	}

	for _, tt := range tests {
		t.Run(tt.line, func(t *testing.T) {
			got := isMarkdownLine(tt.line)
			if got != tt.want {
				t.Errorf("isMarkdownLine(%q) = %v, want %v", tt.line, got, tt.want)
			}
		})
	}
}

func TestClassifyCompletionContext(t *testing.T) {
	tests := []struct {
		name       string
		line       string
		col        int
		knownNames map[string]bool
		want       completionContext
	}{
		{name: "after in space", line: "100 meters in ", col: 14, want: completionContextAfterUnitKeyword},
		{name: "after in typing, euro amount", line: "€100 in US", col: 10, want: completionContextAfterUnitKeyword},
		{name: "after in typing", line: "100 meters in fe", col: 16, want: completionContextAfterUnitKeyword},
		{name: "after as space", line: "price as ", col: 9, want: completionContextAfterUnitKeyword},
		{name: "after to space", line: "100 meters to ", col: 14, want: completionContextAfterUnitKeyword},
		{name: "after to typing", line: "100 meters to fe", col: 16, want: completionContextAfterUnitKeyword},
		{name: "after as typing napkin", line: "price as nap", col: 12, want: completionContextAfterUnitKeyword},
		{name: "general assignment", line: "a = 1 + 1", col: 9, want: completionContextGeneral},
		// "acc" alone — leading IDENT is `acc`, the prefix of registered
		// IDENT-callable function `accumulate`. The completion-lenient
		// classifier (`LooksLikeCalculationForCompletion`) admits this
		// shape so the user gets autocomplete on the first character of
		// a function name. The strict block-detector classifier still
		// rejects bare IDENTs as prose — only the LSP completion path
		// uses the lenient variant. (Earlier 2026-05-06: classified as
		// markdown after Bug B; restored as general 2026-05-08 after
		// the cmw user-flagged regression.)
		{name: "bare identifier function prefix", line: "acc", col: 3, want: completionContextGeneral},
		// "xyz" — single-IDENT line that does NOT match any registered
		// function prefix. The lenient variant correctly rejects it
		// because the admit gate is "matches a recognised IDENT lead",
		// not "is any single IDENT". Arbitrary prose words stay
		// markdown.
		{name: "bare identifier non-function word", line: "xyz", col: 3, want: completionContextMarkdown},
		{name: "markdown heading", line: "# Heading", col: 9, want: completionContextMarkdown},
		{name: "markdown list", line: "- item", col: 6, want: completionContextMarkdown},
		{name: "empty line", line: "", col: 0, want: completionContextMarkdown},

		// Bug B (2026-05-06): the user's repro — typing prose in a text
		// block triggered unit completions (`some te` → `teaspoon`,
		// `terahertz`). The leading IDENT `some` is not in knownNames
		// and not a registered NL trigger / function, so the line is
		// prose and must classify as markdown.
		{name: "prose with two IDENTs (some te)", line: "some te", col: 7, want: completionContextMarkdown},
		{name: "prose mid-sentence", line: "this is a sentence wi", col: 21, want: completionContextMarkdown},

		// Lines that ARE calculations under the registry — admit. The
		// registry exposes `compound` as an NL trigger and `accumulate`
		// as an IDENT-callable function; both should classify as
		// general so the dropdown can surface argument completions.
		{name: "NL trigger leading word", line: "compound 1000 USD", col: 17, want: completionContextGeneral},
		{name: "registered ident function call", line: "accumulate(", col: 11, want: completionContextGeneral},

		// knownNames bridge: a doc-defined variable in the leading
		// position is admitted (e.g. `revenue * 0.1` after `revenue =
		// 1000` earlier in the doc). Without doc context this would
		// be prose; with it, calc.
		{
			name:       "known variable leading reference",
			line:       "revenue * 0.1",
			col:        13,
			knownNames: map[string]bool{"revenue": true},
			want:       completionContextGeneral,
		},

		// Interpolation: cursor inside `{{ ... }}` opens a narrow
		// completion context that only surfaces variable references —
		// the `{{ }}` syntax is reserved for variable interpolation
		// in prose. Other tokens around the prose don't matter.
		{name: "inside interpolation, prefix typed", line: "Hello {{ pri", col: 12, want: completionContextInterpolation},
		{name: "inside interpolation, empty after open", line: "Order total: {{ ", col: 16, want: completionContextInterpolation},
		// Closed interpolation: cursor is after `}}` — back to prose.
		{name: "after closed interpolation, prose continues", line: "Hello {{ price }} now", col: 21, want: completionContextMarkdown},

		// In-flight `@globals.` — the lexer rejects the trailing dot
		// without a following field name and returns no tokens. The
		// classifier must defer to the detector (which has a fast path
		// for `@<letter>`) instead of treating "no tokens" as markdown.
		// Otherwise the LSP suppresses the very globals-fields
		// completions the user is invoking. (Regression: cmw's
		// TestLSPDispatcher_AtGlobalsDot_ReturnsGlobalsFields broke on
		// the v2.2.2 bump.)
		{name: "in-flight @globals. directive", line: "@globals.", col: 9, want: completionContextGeneral},
		{name: "in-flight assignment with @globals.", line: "x = @globals.", col: 13, want: completionContextGeneral},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := classifyCompletionContext(tt.line, tt.col, tt.knownNames)
			if got != tt.want {
				t.Errorf("classifyCompletionContext(%q, %d, %v) = %v, want %v", tt.line, tt.col, tt.knownNames, got, tt.want)
			}
		})
	}
}

// --- Hover helper tests ---

func TestExtractWordAt(t *testing.T) {
	tests := []struct {
		name string
		line string
		col  int
		want string
	}{
		{"at variable", "price = 100", 2, "price"},
		{"at number boundary", "price = 100", 8, "100"},
		{"at operator", "a = b", 2, ""},
		{"empty line", "", 0, ""},
		{"underscore identifier", "my_var = 1", 3, "my_var"},
		// UTF-8: col is in rune positions, not bytes
		{"unicode identifier", "café = 1", 2, "café"},
		{"after unicode", "café = 1", 7, "1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := extractWordAt(tt.line, tt.col)
			if got != tt.want {
				t.Errorf("extractWordAt(%q, %d) = %q, want %q", tt.line, tt.col, got, tt.want)
			}
		})
	}
}

func TestIsIdentifier(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"abc", true},
		{"_var", true},
		{"my_var", true},
		{"var123", true},
		{"123", false},
		{"", false},
		{"a b", false},
		{"a=b", false},
		// Unicode identifiers (CalcMark supports these)
		{"café", true},
		{"日本語", true},
		{"π", true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := isIdentifier(tt.input)
			if got != tt.want {
				t.Errorf("isIdentifier(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

// --- Integration-level tests: evaluate → diagnostics → completions ---

func TestCompletionItems_FunctionsIncluded(t *testing.T) {
	items := functionCompletionItems("")
	if len(items) == 0 {
		t.Fatal("expected function completion items, got none")
	}

	// avg should be in the list
	found := false
	for _, item := range items {
		if item.Label == "avg" {
			found = true
			if item.Kind == nil || *item.Kind != protocol.CompletionItemKindFunction {
				t.Errorf("expected Function kind for avg, got %v", item.Kind)
			}
			break
		}
	}
	if !found {
		t.Error("expected avg in function completion items")
	}
}

func TestCompletionItems_UnitsIncluded(t *testing.T) {
	items := unitCompletionItems("met")
	found := false
	for _, item := range items {
		if strings.HasPrefix(strings.ToLower(item.Label), "met") {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected unit items matching 'met' prefix")
	}
}

func TestCompletionItems_VariablesFromSnapshot(t *testing.T) {
	s := NewServer()
	snap := s.evaluate("price = 100\ntax = 10")

	items := variableCompletionItems(snap, "", 2, "")
	if len(items) == 0 {
		t.Fatal("expected variable completion items")
	}

	found := false
	for _, item := range items {
		if item.Label == "price" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected 'price' in variable completion items")
	}
}

func TestCompletionItems_NLFunctionsIncluded(t *testing.T) {
	items := functionCompletionItems("average")
	found := false
	for _, item := range items {
		if strings.Contains(item.Label, "average") {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected NL function 'average of' in completions for 'average' prefix")
	}
}

// --- Signature help tests ---

func TestExtractFunctionContext(t *testing.T) {
	tests := []struct {
		name     string
		line     string
		col      int
		wantFunc string
		wantIdx  int
	}{
		{"after open paren", "accumulate(", 11, "accumulate", 0},
		{"first param", "accumulate(5%", 13, "accumulate", 0},
		{"after comma", "accumulate(5%, ", 15, "accumulate", 1},
		{"second param typing", "accumulate(5%, 2 ye", 19, "accumulate", 1},
		{"nested deeper", "avg(1, 2, ", 10, "avg", 2},
		{"no function context", "a = 1 + 1", 9, "", -1},
		{"empty line", "", 0, "", -1},
		{"just identifier", "abc", 3, "", -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := extractArgumentContext(tt.line, tt.col)
			if ctx.funcName != tt.wantFunc {
				t.Errorf("extractArgumentContext(%q, %d) func = %q, want %q", tt.line, tt.col, ctx.funcName, tt.wantFunc)
			}
			if ctx.paramIdx != tt.wantIdx {
				t.Errorf("extractArgumentContext(%q, %d) paramIdx = %d, want %d", tt.line, tt.col, ctx.paramIdx, tt.wantIdx)
			}
		})
	}
}

func TestSignatureHelpForFunction(t *testing.T) {
	help := signatureHelpForFunction("avg", 0, false)
	if help == nil {
		t.Fatal("expected signature help for avg, got nil")
	}
	if len(help.Signatures) == 0 {
		t.Fatal("expected at least one signature")
	}
	if len(help.Signatures[0].Parameters) == 0 {
		t.Fatal("expected parameters in signature")
	}
	if help.ActiveParameter == nil {
		t.Fatal("expected active parameter to be set")
	}
}

func TestSignatureHelpForUnknownFunction(t *testing.T) {
	help := signatureHelpForFunction("not_a_function", 0, false)
	if help != nil {
		t.Error("expected nil for unknown function")
	}
}

// --- Document symbol tests ---

func TestGetLineText(t *testing.T) {
	source := "line 0\nline 1\nline 2"
	tests := []struct {
		line int
		want string
	}{
		{0, "line 0"},
		{1, "line 1"},
		{2, "line 2"},
		{-1, ""},
		{10, ""},
	}

	for _, tt := range tests {
		got := getLineText(source, tt.line)
		if got != tt.want {
			t.Errorf("getLineText(source, %d) = %q, want %q", tt.line, got, tt.want)
		}
	}
}

// --- Directive completion behavioral tests ---

// TestDirectiveCompletion_ScaleOfferedWithFrontmatter verifies that typing "@s"
// in a document with scale frontmatter produces an @scale completion item.
func TestDirectiveCompletion_ScaleOfferedWithFrontmatter(t *testing.T) {
	source := "---\nscale:\n  factor: 4\n  unit_categories:\n  - All\n---\na = @s"
	s := NewServer()
	snap := s.evaluate(source)
	if snap.Document == nil {
		t.Fatal("expected document to be parsed")
	}

	prefix := features.ExtractPrefix("a = @s", 6)
	if prefix != "@s" {
		t.Fatalf("extractPrefix = %q, want %q", prefix, "@s")
	}

	items := directiveCompletionItems(snap, prefix)
	found := false
	for _, item := range items {
		if item.InsertText != nil && *item.InsertText == "@scale" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected @scale completion for prefix %q, got %d items", prefix, len(items))
	}
}

// TestDirectiveCompletion_ScaleNotOfferedWithoutFrontmatter verifies that @scale
// is not offered when the document has no scale configuration.
func TestDirectiveCompletion_ScaleNotOfferedWithoutFrontmatter(t *testing.T) {
	source := "a = @s"
	s := NewServer()
	snap := s.evaluate(source)

	items := directiveCompletionItems(snap, "@s")
	for _, item := range items {
		if item.InsertText != nil && *item.InsertText == "@scale" {
			t.Error("should not offer @scale without scale frontmatter")
		}
	}
}

// TestDirectiveCompletion_GlobalsFieldsFromFrontmatter verifies that typing
// "@globals." offers field completions sourced from the document's frontmatter.
func TestDirectiveCompletion_GlobalsFieldsFromFrontmatter(t *testing.T) {
	source := "---\nglobals:\n  tax_rate: 0.32\n  budget: $5000\n---\na = @globals."
	s := NewServer()
	snap := s.evaluate(source)
	if snap.Document == nil {
		t.Fatal("expected document to be parsed")
	}

	prefix := features.ExtractPrefix("a = @globals.", 13)
	if prefix != "@globals." {
		t.Fatalf("extractPrefix = %q, want %q", prefix, "@globals.")
	}

	items := directiveCompletionItems(snap, prefix)
	if len(items) != 2 {
		t.Fatalf("expected 2 globals field completions, got %d", len(items))
	}

	names := map[string]bool{}
	for _, item := range items {
		if item.InsertText != nil {
			names[*item.InsertText] = true
		}
	}
	if !names["@globals.tax_rate"] {
		t.Error("expected @globals.tax_rate completion")
	}
	if !names["@globals.budget"] {
		t.Error("expected @globals.budget completion")
	}
}

// TestDirectiveCompletion_GlobalsFieldNarrowedByPrefix verifies that typing
// "@globals.t" narrows to only matching fields.
func TestDirectiveCompletion_GlobalsFieldNarrowedByPrefix(t *testing.T) {
	source := "---\nglobals:\n  tax_rate: 0.32\n  budget: $5000\n---\na = @globals.t"
	s := NewServer()
	snap := s.evaluate(source)

	items := directiveCompletionItems(snap, "@globals.t")
	if len(items) != 1 {
		t.Fatalf("expected 1 completion for @globals.t, got %d", len(items))
	}
	if items[0].InsertText == nil || *items[0].InsertText != "@globals.tax_rate" {
		t.Errorf("expected @globals.tax_rate, got %v", items[0].InsertText)
	}
}

// TestDirectiveCompletion_NonDirectivePrefixReturnsNothing verifies that
// directive completions are not offered for non-@ prefixes.
func TestDirectiveCompletion_NonDirectivePrefixReturnsNothing(t *testing.T) {
	source := "---\nscale:\n  factor: 4\n  unit_categories: [All]\n---\na = sc"
	s := NewServer()
	snap := s.evaluate(source)

	items := directiveCompletionItems(snap, "sc")
	if len(items) != 0 {
		t.Errorf("expected 0 directive completions for non-@ prefix, got %d", len(items))
	}
}

// --- WebSocket API tests ---

// TestServeWebSocket_MethodExists verifies that ServeWebSocket is exported and callable.
// A full integration test requires a real WebSocket connection, but this confirms the
// method exists with the correct signature and the server can be constructed.
func TestServeWebSocket_MethodExists(t *testing.T) {
	s := NewServer()

	// Verify the method exists by taking its address. This is a compile-time
	// check that the method signature is correct.
	_ = s.ServeWebSocket

	// Verify the server is fully initialized (same check as other tests)
	snap := s.evaluate("a = 1")
	if snap.Document == nil {
		t.Fatal("server should be functional after construction")
	}
}

// A document that runs past the time limit says so instead of holding the
// editor up, and the next evaluation is unaffected.
func TestEvaluationTimeoutIsReported(t *testing.T) {
	s := NewServer()
	timeouts := func(snap *DocumentSnapshot) int {
		n := 0
		for _, d := range snap.Diagnostics {
			if d.Code == "timeout" {
				n++
			}
		}
		return n
	}

	expired, cancel := context.WithCancel(context.Background())
	cancel()
	snap := &DocumentSnapshot{}
	doc, err := specDoc.NewDocument("a = 1\n\ntext\n\nb = 2\n")
	if err != nil {
		t.Fatal(err)
	}
	s.runEvaluation(expired, snap, doc)
	if got := timeouts(snap); got != 1 {
		t.Errorf("canceled: %d timeout diagnostics, want 1", got)
	}
	if snap.Evaluator == nil {
		t.Fatal("canceled: no evaluator on the snapshot")
	}
	if _, ok := snap.Evaluator.GetEnvironment().Get("b"); ok {
		t.Error("canceled: b was still evaluated")
	}

	if got := timeouts(s.evaluate("a = 1\n\ntext\n\nb = 2\n")); got != 0 {
		t.Errorf("in time: %d timeout diagnostics, want 0", got)
	}
}
