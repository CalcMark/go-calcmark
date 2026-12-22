package calcmark

import (
	"strings"
	"testing"
)

// simpleTemplate is a minimal Go template for testing template wrapping.
const simpleTemplate = `<!DOCTYPE html>
<html>
<head><title>Test</title></head>
<body>
{{if .Content}}
<div class="embedded">{{.Content}}</div>
{{else}}
{{range .Blocks}}
{{if eq .Type "calculation"}}
<div class="calc">
{{range .SourceLines}}<div>{{.Source}}{{if .Result}} = {{.Result}}{{end}}</div>
{{end}}
</div>
{{else}}
<div class="text">{{.HTML}}</div>
{{end}}
{{end}}
{{end}}
</body>
</html>`

// T1: cm mode, markdown output (existing behavior, must not regress)
func TestConvert_CM_Markdown(t *testing.T) {
	input := "price = 100 USD\ntax = 8.5%\ntotal = price + tax"
	result, err := Convert(input, Options{
		Format: "md",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result == "" {
		t.Fatal("expected non-empty result")
	}
	// Markdown output should contain the variable names and computed results
	if !strings.Contains(result, "price") {
		t.Error("expected result to contain 'price'")
	}
	if !strings.Contains(result, "total") {
		t.Error("expected result to contain 'total'")
	}
	if !strings.Contains(result, "108.50") {
		t.Errorf("expected computed total 108.50 in result, got:\n%s", result)
	}
}

// T2: cm mode, html output with template
func TestConvert_CM_HTMLWithTemplate(t *testing.T) {
	input := "price = 100 USD"
	result, err := Convert(input, Options{
		Format:   "html",
		Template: simpleTemplate,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Should be a full HTML document using our template
	if !strings.Contains(result, "<!DOCTYPE html>") {
		t.Error("expected full HTML document with DOCTYPE")
	}
	if !strings.Contains(result, "<title>Test</title>") {
		t.Error("expected template title")
	}
	if !strings.Contains(result, "price") {
		t.Error("expected result to contain 'price'")
	}
	if !strings.Contains(result, "100.00") {
		t.Errorf("expected computed value 100.00 in result, got:\n%s", result)
	}
}

// T3: cm mode, html output without template → fragment
func TestConvert_CM_HTMLFragment(t *testing.T) {
	input := "price = 100 USD"
	result, err := Convert(input, Options{
		Format: "html",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result == "" {
		t.Fatal("expected non-empty result")
	}
	// Default template includes DOCTYPE — a fragment would not.
	// However, the default go-calcmark HTML template IS a full document.
	// The plan says "fragment by default" means no template = use default template.
	// Actually, re-reading the plan: "HTML output returns fragments by default —
	// no <html>/<head>/<body>. An optional Go template wraps fragments into full documents."
	// So with no template, we should get a fragment.
	if strings.Contains(result, "<!DOCTYPE") {
		t.Error("expected HTML fragment (no DOCTYPE), got full document")
	}
	if strings.Contains(result, "<html") {
		t.Error("expected HTML fragment (no <html> tag)")
	}
	// Should still contain the formatted content
	if !strings.Contains(result, "price") {
		t.Error("expected result to contain 'price'")
	}
	if !strings.Contains(result, "100.00") {
		t.Errorf("expected computed value 100.00 in result, got:\n%s", result)
	}
}

// T10: locale option works in both modes
func TestConvert_CM_Locale(t *testing.T) {
	input := "price = 1234.56 EUR"
	result, err := Convert(input, Options{
		Format: "md",
		Locale: "de-DE",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// German locale should use comma as decimal separator
	// and period as thousands separator: 1.234,56
	if !strings.Contains(result, "1.234,56") {
		t.Errorf("expected German-formatted number '1.234,56' in result, got:\n%s", result)
	}
}

// T3b: cm mode, default format should be html
func TestConvert_CM_DefaultFormat(t *testing.T) {
	input := "x = 42"
	result, err := Convert(input, Options{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Default format is html, no template = fragment
	if !strings.Contains(result, "42") {
		t.Fatalf("expected computed result 42 in HTML fragment, got:\n%s", result)
	}
	if strings.Contains(result, "<!DOCTYPE") {
		t.Error("expected HTML fragment by default (no DOCTYPE)")
	}
}

// Test that empty input returns an error
func TestConvert_EmptyInput(t *testing.T) {
	_, err := Convert("", Options{Format: "md"})
	if err == nil {
		t.Error("expected error for empty input")
	}
}

// Test that whitespace-only input returns an error
func TestConvert_WhitespaceInput(t *testing.T) {
	_, err := Convert("   \n\t\n  ", Options{Format: "md"})
	if err == nil {
		t.Error("expected error for whitespace-only input")
	}
}

// Test that unknown format returns an error
func TestConvert_UnknownFormat(t *testing.T) {
	_, err := Convert("x = 1", Options{Format: "xml"})
	if err == nil {
		t.Error("expected error for unknown format")
	}
	if !strings.Contains(err.Error(), "unknown format") {
		t.Errorf("expected 'unknown format' error, got: %v", err)
	}
}

// --- Embedded mode tests ---

// T4: embedded mode, markdown output (blocks replaced, prose unchanged)
func TestConvert_Embedded_Markdown(t *testing.T) {
	input := "# Budget\n\n```cm\nprice = 100 USD\n```\n\nSome prose.\n"
	result, err := Convert(input, Options{
		Mode:   Embedded,
		Format: "md",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Prose should be preserved
	if !strings.Contains(result, "# Budget") {
		t.Error("expected heading to be preserved")
	}
	if !strings.Contains(result, "Some prose.") {
		t.Error("expected prose to be preserved")
	}
	// CalcMark block should be replaced with evaluated output
	if strings.Contains(result, "```cm") {
		t.Error("expected cm fence to be replaced with evaluated output")
	}
	// Should contain the evaluated result
	if !strings.Contains(result, "price") || !strings.Contains(result, "100.00") {
		t.Errorf("expected evaluated output with price and 100.00, got:\n%s", result)
	}
}

// T8: embedded mode, block with evaluation error → inline error blockquote
func TestConvert_Embedded_BlockError(t *testing.T) {
	input := "# Test\n\n```cm\nx = unknown_var + 1\n```\n"
	result, err := Convert(input, Options{
		Mode:   Embedded,
		Format: "md",
	})
	// Error should be non-nil (signals block failures)
	if err == nil {
		t.Error("expected non-nil error for block with evaluation issues")
	}
	// But result should still contain output (partial success)
	if result == "" {
		t.Fatal("expected non-empty result even with block errors")
	}
	if !strings.Contains(result, "# Test") {
		t.Error("expected heading to be preserved")
	}
	// Must contain inline error marker referencing the error
	if !strings.Contains(result, "**Error:**") || !strings.Contains(result, "unknown_var") {
		t.Errorf("expected inline **Error:** mentioning unknown_var, got:\n%s", result)
	}
}

// Embedded island fence with its own frontmatter scales independently and does
// not leak variables into or read variables from surrounding fences.
func TestConvert_Embedded_IslandFence(t *testing.T) {
	input := strings.Join([]string{
		"# Recipe",
		"",
		"```cm",
		"base = 10",
		"```",
		"",
		"```cm",
		"---",
		"scale: 2",
		"---",
		"flour = 5 cups",
		"```",
		"",
		"```cm",
		"doubled = base * 2",
		"```",
		"",
	}, "\n")

	result, err := Convert(input, Options{
		Mode:   Embedded,
		Format: "md",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v\nresult:\n%s", err, result)
	}
	// Island fence scaled 5 cups by 2 → 10 cups
	if !strings.Contains(result, "flour") || !strings.Contains(result, "10") {
		t.Errorf("expected scaled island result in output, got:\n%s", result)
	}
	// Downstream fence still sees shared `base = 10` → `doubled = 20` (unscaled!)
	if !strings.Contains(result, "doubled") || !strings.Contains(result, "20") {
		t.Errorf("expected unscaled shared variable doubled = 20, got:\n%s", result)
	}

	// Island fence with invalid frontmatter produces an inline error blockquote.
	badIsland := "# Bad Island\n\n```cm\n---\nscale: not_a_number\n---\nx = 1\n```\n"
	badOut, badErr := Convert(badIsland, Options{
		Mode:   Embedded,
		Format: "md",
	})
	if badErr == nil {
		t.Fatal("expected error for island fence with invalid frontmatter")
	}
	if !strings.Contains(badOut, "> ") {
		t.Errorf("expected inline error blockquote for invalid island fence, got:\n%s", badOut)
	}
}

// T9: embedded mode preserves frontmatter passthrough
func TestConvert_Embedded_FrontmatterPreserved(t *testing.T) {
	input := "---\ntitle: Test Doc\n---\n\n# Doc\n\n```cm\nx = 42\n```\n"
	result, err := Convert(input, Options{
		Mode:   Embedded,
		Format: "md",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Frontmatter should be preserved as-is
	if !strings.Contains(result, "---\ntitle: Test Doc\n---") {
		t.Errorf("expected frontmatter to be preserved, got:\n%s", result)
	}
	// Heading should be preserved
	if !strings.Contains(result, "# Doc") {
		t.Error("expected heading to be preserved")
	}
}

// T5: embedded mode, html fragment (new)
func TestConvert_Embedded_HTMLFragment(t *testing.T) {
	input := "# Budget\n\n```cm\nprice = 100 USD\n```\n\nSome prose.\n"
	result, err := Convert(input, Options{
		Mode:   Embedded,
		Format: "html",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Should be an HTML fragment (no DOCTYPE, no <html> tag)
	if strings.Contains(result, "<!DOCTYPE") {
		t.Error("expected HTML fragment, got full document")
	}
	// Should contain goldmark-rendered heading
	if !strings.Contains(result, "<h1") {
		t.Error("expected <h1> heading in goldmark output")
	}
	// Should contain prose as paragraph
	if !strings.Contains(result, "Some prose.") {
		t.Error("expected prose paragraph in output")
	}
	// Should contain evaluated CalcMark output (rendered as HTML table or similar)
	if !strings.Contains(result, "price") {
		t.Error("expected evaluated CalcMark content")
	}
}

// T6: embedded mode, html with template (what Lark uses)
func TestConvert_Embedded_HTMLWithTemplate(t *testing.T) {
	input := "# Budget\n\n```cm\nprice = 100 USD\n```\n"
	result, err := Convert(input, Options{
		Mode:     Embedded,
		Format:   "html",
		Template: simpleTemplate,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Should be a full HTML document using our template
	if !strings.Contains(result, "<!DOCTYPE html>") {
		t.Error("expected full HTML document with DOCTYPE")
	}
	if !strings.Contains(result, "<title>Test</title>") {
		t.Error("expected template title")
	}
	// Content should be inside the embedded div
	if !strings.Contains(result, `class="embedded"`) {
		t.Error("expected embedded content wrapper from template")
	}
	// Should contain goldmark-rendered content
	if !strings.Contains(result, "<h1") {
		t.Error("expected <h1> heading in goldmark output")
	}
}

// T7: embedded mode, no calcmark blocks → passthrough
func TestConvert_Embedded_NoBlocks(t *testing.T) {
	input := "# Just Markdown\n\nNo calcmark here.\n"
	result, err := Convert(input, Options{
		Mode:   Embedded,
		Format: "html",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Should contain goldmark-rendered heading and paragraph
	if !strings.Contains(result, "<h1") {
		t.Error("expected <h1> heading")
	}
	if !strings.Contains(result, "No calcmark here.") {
		t.Error("expected prose content")
	}
}

// T9b: embedded mode, frontmatter stripped from HTML output
func TestConvert_Embedded_FrontmatterStrippedFromHTML(t *testing.T) {
	input := "---\ntitle: Test Doc\n---\n\n# Doc\n\n```cm\nx = 42\n```\n"
	result, err := Convert(input, Options{
		Mode:   Embedded,
		Format: "html",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Frontmatter should NOT appear in the HTML output
	if strings.Contains(result, "title: Test Doc") {
		t.Error("expected frontmatter to be stripped from HTML output")
	}
	// The heading should still be there
	if !strings.Contains(result, "<h1") {
		t.Error("expected heading in HTML output")
	}
}

// T4b: embedded mode with multiple blocks
func TestConvert_Embedded_MultipleBlocks(t *testing.T) {
	input := "# Report\n\n```cm\na = 10\n```\n\nMiddle text.\n\n```cm\nb = 20\n```\n\nEnd.\n"
	result, err := Convert(input, Options{
		Mode:   Embedded,
		Format: "md",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, "# Report") {
		t.Error("expected heading preserved")
	}
	if !strings.Contains(result, "Middle text.") {
		t.Error("expected middle prose preserved")
	}
	if !strings.Contains(result, "End.") {
		t.Error("expected end prose preserved")
	}
	// Both cm fences should be gone
	if strings.Contains(result, "```cm") {
		t.Error("expected all cm fences to be replaced")
	}
}

// Footnotes are standard Markdown and must render as proper HTML links.
func TestConvert_Embedded_Footnotes(t *testing.T) {
	input := "Text with a footnote[^1].\n\n[^1]: This is the footnote content.\n"
	result, err := Convert(input, Options{
		Mode:   Embedded,
		Format: "html",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Footnote reference should become a link, not literal "[^1]"
	if strings.Contains(result, "[^1]") {
		t.Error("footnote not rendered — literal [^1] found in HTML output")
	}
	// Should contain a footnote backref or footnote section
	if !strings.Contains(result, "footnote") {
		t.Error("expected footnote HTML elements in output")
	}
}

// Cross-block footnote resolution (issue #129). Reference and
// definition live in DIFFERENT text blocks split by a calc block in
// the default (CM) flow; the reference must still resolve to a
// clickable link rather than render as literal `[^note1]`.
func TestConvert_CM_FootnotesAcrossCalcBlocks(t *testing.T) {
	// CalcMark document shape: text block, then a calc block (a
	// bare assignment line is one), then the footnote definition
	// in a second text block.
	input := "Reference here.[^note1]\n\nx = 42\n\n[^note1]: Cross-block footnote definition.\n"

	result, err := Convert(input, Options{
		Mode:   CM,
		Format: "html",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Contains(result, "[^note1]") {
		t.Errorf("footnote ref unresolved — literal [^note1] in output:\n%s", result)
	}
	if !strings.Contains(result, "footnote") {
		t.Errorf("expected a footnote section/backref in output:\n%s", result)
	}
}
