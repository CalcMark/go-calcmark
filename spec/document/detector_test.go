package document

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/CalcMark/go-calcmark/v2/spec/lexer"
)

func TestBlockDetection(t *testing.T) {
	detector := NewDetector()

	tests := []struct {
		name          string
		source        string
		expectedTypes []BlockType
		expectedCount int
	}{
		{
			name:          "single calc line",
			source:        "x = 10",
			expectedTypes: []BlockType{BlockCalculation},
			expectedCount: 1,
		},
		{
			name:          "two calc lines",
			source:        "x = 10\ny = 20",
			expectedTypes: []BlockType{BlockCalculation},
			expectedCount: 1,
		},
		{
			name:          "calc then text",
			source:        "x = 10\n# Header",
			expectedTypes: []BlockType{BlockCalculation, BlockText},
			expectedCount: 2,
		},
		{
			name:          "calc with 1 empty line (stays in block)",
			source:        "x = 10\n\ny = 20",
			expectedTypes: []BlockType{BlockCalculation},
			expectedCount: 1,
		},
		{
			name:          "calc with 2 empty lines (splits blocks)",
			source:        "x = 10\n\n\ny = 20",
			expectedTypes: []BlockType{BlockCalculation, BlockCalculation},
			expectedCount: 2,
		},
		{
			name:          "text then calc then text",
			source:        "# Header\nx = 10\nMore text",
			expectedTypes: []BlockType{BlockText, BlockCalculation, BlockText},
			expectedCount: 3,
		},
		{
			name:          "ordered list is text not calc",
			source:        "1. First\n2. Second\n3. Third",
			expectedTypes: []BlockType{BlockText},
			expectedCount: 1,
		},
		{
			name:          "ordered list mixed with calc",
			source:        "1. First item\nx = 10\n2. Second item",
			expectedTypes: []BlockType{BlockText, BlockCalculation, BlockText},
			expectedCount: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			blocks, err := detector.DetectBlocks(tt.source)
			if err != nil {
				t.Fatalf("DetectBlocks() error = %v", err)
			}

			if len(blocks) != tt.expectedCount {
				t.Errorf("Expected %d blocks, got %d", tt.expectedCount, len(blocks))
			}

			for i, expectedType := range tt.expectedTypes {
				if i >= len(blocks) {
					break
				}
				if blocks[i].Type() != expectedType {
					t.Errorf("Block %d: expected type %v, got %v", i, expectedType, blocks[i].Type())
				}
			}
		})
	}
}

func TestMarkdownWithBoldText(t *testing.T) {
	detector := NewDetector()

	// Test that markdown bold syntax (**text**) is correctly identified as text
	tests := []struct {
		name   string
		source string
		isText bool
	}{
		{
			name:   "bold text in sentence",
			source: "This tests the **two empty line rule** for creating hard block boundaries.",
			isText: true,
		},
		{
			name:   "heading with bold",
			source: "# Block **Boundary** Rules",
			isText: true,
		},
		{
			name:   "sentence with numbers and bold",
			source: "There are **10 ways** to do this.",
			isText: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			blocks, err := detector.DetectBlocks(tt.source)
			if err != nil {
				t.Fatalf("DetectBlocks() error = %v, want nil", err)
			}

			if len(blocks) != 1 {
				t.Fatalf("Expected 1 block, got %d", len(blocks))
			}

			if tt.isText && blocks[0].Type() != BlockText {
				t.Errorf("Expected TextBlock, got %v", blocks[0].Type())
			}
		})
	}
}

func TestPowerOperatorNotConfusedWithMarkdown(t *testing.T) {
	detector := NewDetector()

	// Test that actual power operators are still detected as calculations
	tests := []struct {
		name   string
		source string
		isCalc bool
	}{
		{
			name:   "power operator with spaces",
			source: "2 ** 3",
			isCalc: true,
		},
		{
			name:   "power in expression",
			source: "x = 2 ** 10",
			isCalc: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			blocks, err := detector.DetectBlocks(tt.source)
			if err != nil {
				t.Fatalf("DetectBlocks() error = %v, want nil", err)
			}

			if len(blocks) != 1 {
				t.Fatalf("Expected 1 block, got %d", len(blocks))
			}

			if tt.isCalc && blocks[0].Type() != BlockCalculation {
				t.Errorf("Expected CalcBlock, got %v", blocks[0].Type())
			}
		})
	}
}

func TestMultilineWithMarkdownBold(t *testing.T) {
	detector := NewDetector()

	// Test multiline documents with bold markdown
	source := `# Block Boundary Rules Test

This tests the **two empty line rule** for creating hard block boundaries.

## Same Type, One Empty Line

x = 10

y = 20`

	blocks, err := detector.DetectBlocks(source)
	if err != nil {
		t.Fatalf("DetectBlocks() error = %v, want nil", err)
	}

	t.Logf("Got %d blocks", len(blocks))
	for i, b := range blocks {
		t.Logf("  Block %d: type=%v, lines=%d", i, b.Type(), len(b.Source()))
	}
}

func TestFileContentFromBlockBoundaries(t *testing.T) {
	detector := NewDetector()

	// This is the exact content from block_boundaries.cm
	source := `# Block Boundary Rules Test

This tests the **two empty line rule** for creating hard block boundaries.

## Same Type, One Empty Line

x = 10

y = 20

These two calculations should be in the SAME CalcBlock.

## Same Type, Two Empty Lines

a = 1


b = 2

These should be in DIFFERENT CalcBlocks (two empty lines = hard boundary).

## Different Types Always Split

c = 3

This is text.

d = 4

Even with one empty line, different types create boundaries.

## Text Blocks with Two Empty Lines

First text paragraph.


Second text paragraph.

These should be separate TextBlocks.

## Text Blocks with One Empty Line

First paragraph.

Second paragraph.

These should be in the SAME TextBlock.
`

	blocks, err := detector.DetectBlocks(source)
	if err != nil {
		t.Fatalf("DetectBlocks() error = %v, want nil", err)
	}

	t.Logf("Got %d blocks", len(blocks))
	for i, b := range blocks {
		t.Logf("  Block %d: type=%v, lines=%d", i, b.Type(), len(b.Source()))
		for j, line := range b.Source() {
			t.Logf("    Line %d: %q", j, line)
		}
	}
}

func TestQuantityLiterals(t *testing.T) {
	detector := NewDetector()

	// Test that quantity literals (number + unit) are detected as calculations
	tests := []struct {
		name   string
		source string
		isCalc bool
	}{
		{"number with unit", "10 meters", true},
		{"unit conversion", "10 meters in feet", true},
		{"currency amount", "$100", true},
		{"plain number", "42", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			blocks, err := detector.DetectBlocks(tt.source)
			if err != nil {
				t.Fatalf("DetectBlocks error: %v", err)
			}

			if len(blocks) != 1 {
				t.Fatalf("Expected 1 block, got %d", len(blocks))
			}

			isCalc := blocks[0].Type() == BlockCalculation
			if isCalc != tt.isCalc {
				t.Errorf("Expected isCalc=%v, got %v for %q", tt.isCalc, isCalc, tt.source)
				// Debug: show what the lexer produces
				lex := lexer.NewLexer(tt.source)
				tokens, _ := lex.Tokenize()
				for i, tok := range tokens {
					t.Logf("  Token %d: %v", i, tok)
				}
			}
		})
	}
}

// --- Phase 2: CommonMark detector gap tests ---
// These tests verify that the detector correctly classifies CommonMark constructs.

func TestReferenceStyleLinkDefinition(t *testing.T) {
	detector := NewDetector()

	tests := []struct {
		name   string
		line   string
		isCalc bool
	}{
		{"simple reference", "[wiki]: https://en.wikipedia.org", false},
		{"reference with title", `[example]: https://example.com "Example"`, false},
		{"short reference", "[1]: http://example.com", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isCalc, err := detector.IsCalculation(tt.line)
			if err != nil {
				t.Fatalf("IsCalculation error: %v", err)
			}
			if isCalc != tt.isCalc {
				t.Errorf("IsCalculation(%q) = %v, want %v", tt.line, isCalc, tt.isCalc)
			}
		})
	}
}

func TestSetextHeadingKeepsSameBlock(t *testing.T) {
	detector := NewDetector()

	tests := []struct {
		name          string
		source        string
		expectedTypes []BlockType
		expectedCount int
	}{
		{
			name:          "setext H1 with ===",
			source:        "Heading\n=======",
			expectedTypes: []BlockType{BlockText},
			expectedCount: 1,
		},
		{
			name:          "setext H2 with ---",
			source:        "Heading\n-------",
			expectedTypes: []BlockType{BlockText},
			expectedCount: 1,
		},
		{
			name:          "setext heading followed by calc",
			source:        "Heading\n=======\nx = 10",
			expectedTypes: []BlockType{BlockText, BlockCalculation},
			expectedCount: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			blocks, err := detector.DetectBlocks(tt.source)
			if err != nil {
				t.Fatalf("DetectBlocks error: %v", err)
			}

			if len(blocks) != tt.expectedCount {
				t.Errorf("Expected %d blocks, got %d", tt.expectedCount, len(blocks))
				for i, b := range blocks {
					t.Logf("  Block %d: type=%v lines=%v", i, b.Type(), b.Source())
				}
			}

			for i, expectedType := range tt.expectedTypes {
				if i >= len(blocks) {
					break
				}
				if blocks[i].Type() != expectedType {
					t.Errorf("Block %d: expected type %v, got %v", i, expectedType, blocks[i].Type())
				}
			}
		})
	}
}

func TestHorizontalRuleAfterBlankLine(t *testing.T) {
	detector := NewDetector()

	tests := []struct {
		name   string
		line   string
		isCalc bool
	}{
		{"triple dash", "---", false},
		{"triple asterisk", "***", false},
		{"triple underscore", "___", false},
		{"spaced dashes", "- - -", false},
		{"spaced asterisks", "* * *", false},
		{"long dashes", "----------", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isCalc, err := detector.IsCalculation(tt.line)
			if err != nil {
				t.Fatalf("IsCalculation error: %v", err)
			}
			if isCalc != tt.isCalc {
				t.Errorf("IsCalculation(%q) = %v, want %v", tt.line, isCalc, tt.isCalc)
			}
		})
	}
}

func TestFencedCodeBlockFence(t *testing.T) {
	detector := NewDetector()

	tests := []struct {
		name   string
		line   string
		isCalc bool
	}{
		{"backtick fence", "```", false},
		{"tilde fence", "~~~", false},
		{"backtick with lang", "```go", false},
		{"long backtick fence", "````", false},
		{"long tilde fence", "~~~~", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isCalc, err := detector.IsCalculation(tt.line)
			if err != nil {
				t.Fatalf("IsCalculation error: %v", err)
			}
			if isCalc != tt.isCalc {
				t.Errorf("IsCalculation(%q) = %v, want %v", tt.line, isCalc, tt.isCalc)
			}
		})
	}
}

func TestFencedCodeBlockContentsStayInTextBlock(t *testing.T) {
	detector := NewDetector()

	// Lines inside a fenced code block that look like calculations
	// must NOT be classified as CalcBlocks
	source := "```\nx = 10\ny = x * 2\n```"

	blocks, err := detector.DetectBlocks(source)
	if err != nil {
		t.Fatalf("DetectBlocks error: %v", err)
	}

	if len(blocks) != 1 {
		t.Errorf("Expected 1 TextBlock for fenced code block, got %d blocks", len(blocks))
		for i, b := range blocks {
			t.Logf("  Block %d: type=%v lines=%v", i, b.Type(), b.Source())
		}
		return
	}

	if blocks[0].Type() != BlockText {
		t.Errorf("Fenced code block should be TextBlock, got %v", blocks[0].Type())
	}
}

func TestIndentedCodeBlock(t *testing.T) {
	detector := NewDetector()

	tests := []struct {
		name   string
		line   string
		isCalc bool
	}{
		{"4-space indent with calc syntax", "    x = 10", false},
		{"tab indent with calc syntax", "\tx = 10", false},
		{"8-space indent", "        y = 20", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isCalc, err := detector.IsCalculation(tt.line)
			if err != nil {
				t.Fatalf("IsCalculation error: %v", err)
			}
			if isCalc != tt.isCalc {
				t.Errorf("IsCalculation(%q) = %v, want %v", tt.line, isCalc, tt.isCalc)
			}
		})
	}
}

func TestPlusListMarker(t *testing.T) {
	detector := NewDetector()

	tests := []struct {
		name   string
		line   string
		isCalc bool
	}{
		{"plus list item", "+ First item", false},
		{"plus with nested", "+ Nested item here", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isCalc, err := detector.IsCalculation(tt.line)
			if err != nil {
				t.Fatalf("IsCalculation error: %v", err)
			}
			if isCalc != tt.isCalc {
				t.Errorf("IsCalculation(%q) = %v, want %v", tt.line, isCalc, tt.isCalc)
			}
		})
	}
}

func TestImageSyntax(t *testing.T) {
	detector := NewDetector()

	tests := []struct {
		name   string
		line   string
		isCalc bool
	}{
		{"simple image", "![alt text](image.png)", false},
		{"image with title", `![photo](pic.jpg "A photo")`, false},
		{"image at line start", "![diagram](https://example.com/diagram.svg)", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isCalc, err := detector.IsCalculation(tt.line)
			if err != nil {
				t.Fatalf("IsCalculation error: %v", err)
			}
			if isCalc != tt.isCalc {
				t.Errorf("IsCalculation(%q) = %v, want %v", tt.line, isCalc, tt.isCalc)
			}
		})
	}
}

func TestEmptyLineDelimiter(t *testing.T) {
	detector := NewDetector()

	// 2 consecutive empty lines = block boundary
	source := `x = 10


y = 20`

	blocks, err := detector.DetectBlocks(source)
	if err != nil {
		t.Fatalf("DetectBlocks() error = %v", err)
	}

	if len(blocks) != 2 {
		t.Errorf("Expected 2 blocks (split by 2 empty lines), got %d", len(blocks))
	}

	// Both should be calc blocks
	for i, block := range blocks {
		if block.Type() != BlockCalculation {
			t.Errorf("Block %d should be calculation, got %v", i, block.Type())
		}
	}
}

// TestNLFunctionVariableDetection verifies that NL function syntax with variable
// references is classified as calculation, not prose.
func TestNLFunctionVariableDetection(t *testing.T) {
	detector := NewDetector()

	calcTests := []string{
		"compress data using gzip",
		"read data from ssd",
		"transfer data across regional gigabit",
		"result = compress data using gzip",
		"result = read data from ssd",
	}
	for _, input := range calcTests {
		t.Run("calc:"+input, func(t *testing.T) {
			blocks, err := detector.DetectBlocks(input)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}
			if len(blocks) != 1 {
				t.Fatalf("Expected 1 block, got %d", len(blocks))
			}
			if blocks[0].Type() != BlockCalculation {
				t.Errorf("Expected calculation, got %v for %q", blocks[0].Type(), input)
			}
		})
	}

	proseTests := []string{
		"Read more about this topic",
		"Compress your files before uploading",
		"Transfer money to your account",
	}
	for _, input := range proseTests {
		t.Run("prose:"+input, func(t *testing.T) {
			blocks, err := detector.DetectBlocks(input)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}
			if len(blocks) != 1 {
				t.Fatalf("Expected 1 block, got %d", len(blocks))
			}
			if blocks[0].Type() != BlockText {
				t.Errorf("Expected text, got %v for %q", blocks[0].Type(), input)
			}
		})
	}
}

// TestStandaloneSumOfDetection verifies that standalone sum/sum of calls
// are classified as calculations, not prose.
func TestStandaloneSumOfDetection(t *testing.T) {
	detector := NewDetector()

	calcTests := []string{
		"sum of 1, 2, 3",
		"sum of $100, $200",
		"sum of 1 kg, 500 g",
		"sum(1, 2, 3)",
		"sum($100, $200)",
	}
	for _, input := range calcTests {
		t.Run(input, func(t *testing.T) {
			blocks, err := detector.DetectBlocks(input)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}
			if len(blocks) != 1 {
				t.Fatalf("Expected 1 block, got %d", len(blocks))
			}
			if blocks[0].Type() != BlockCalculation {
				t.Errorf("Expected calculation, got %v for %q", blocks[0].Type(), input)
			}
		})
	}
}

// TestDetector_PercentOfPartialIsCalc — User-asked 2026-05-07: typing
// `5% of` (with the RHS not yet entered) currently classified as text
// because the strict parser rejected the partial input. The user
// expected to stay in calc context the whole way through — `5% of` is
// unambiguously calc-shape and the editor should not flip out of
// calc mode just because the line isn't finished yet.
//
// The fix admits parser-rejected lines as calc when the leading token
// is one English prose never starts with (numbers, `=`, `(`, `@`,
// currency, unary minus). NL-trigger English prose like
// `Read more...` (IDENT-leading) stays text per the parser's
// rejection — that's the regression line tested in
// `TestNLFunctionVariableDetection`.
func TestDetector_PercentOfPartialIsCalc(t *testing.T) {
	detector := NewDetector()

	// Calc-shape: every form of percent-of, complete or in-flight.
	calcCases := []string{
		"5%",
		"5% of",
		"5% of 10",
		"5% of revenue",
		"x = 5% of 10",
		"x = 10% of revenue",
	}
	for _, src := range calcCases {
		t.Run("calc:"+src, func(t *testing.T) {
			blocks, err := detector.DetectBlocks(src)
			if err != nil {
				t.Fatalf("DetectBlocks(%q) error: %v", src, err)
			}
			if len(blocks) != 1 {
				t.Fatalf("Expected 1 block for %q, got %d", src, len(blocks))
			}
			if blocks[0].Type() != BlockCalculation {
				t.Errorf("Expected calculation for %q, got %v", src, blocks[0].Type())
			}
		})
	}

	// Other unambiguous calc-shape leaders — pin the broader contract,
	// not just `5% of`. Each line parser-rejects (incomplete) but
	// MUST classify as calc because English prose never starts this
	// way.
	otherUnambiguous := []string{
		"5K",   // NUMBER_K leading
		"5 +",  // NUMBER + binary op (in-flight)
		"(5",   // open paren
		"= 5",  // anonymous calc
		"$1k",  // currency leading
		"-5 +", // unary minus + in-flight
	}
	for _, src := range otherUnambiguous {
		t.Run("calc:"+src, func(t *testing.T) {
			blocks, err := detector.DetectBlocks(src)
			if err != nil {
				t.Fatalf("DetectBlocks(%q) error: %v", src, err)
			}
			if len(blocks) != 1 {
				t.Fatalf("Expected 1 block for %q, got %d", src, len(blocks))
			}
			if blocks[0].Type() != BlockCalculation {
				t.Errorf("Expected calculation for %q, got %v", src, blocks[0].Type())
			}
		})
	}

	// Regression-safety: NL-trigger English prose stays text. The
	// IDENT-leading + parser-rejected combination is the prose
	// signal; the fix narrows the parser-failure fallback to non-
	// IDENT leaders so these stay classified correctly.
	textCases := []string{
		"Read more about this topic",
		"Compress your files before uploading",
		"Transfer money to your account",
	}
	for _, src := range textCases {
		t.Run("text:"+src, func(t *testing.T) {
			blocks, err := detector.DetectBlocks(src)
			if err != nil {
				t.Fatalf("DetectBlocks(%q) error: %v", src, err)
			}
			if len(blocks) != 1 {
				t.Fatalf("Expected 1 block for %q, got %d", src, len(blocks))
			}
			if blocks[0].Type() != BlockText {
				t.Errorf("Expected text for %q, got %v", src, blocks[0].Type())
			}
		})
	}
}

// TestDirectiveReferenceDetection verifies that lines containing @directive
// references are classified as calculations.
func TestDirectiveReferenceDetection(t *testing.T) {
	detector := NewDetector()

	calcTests := []struct {
		name   string
		source string
	}{
		{"assignment with @scale", "per_loaf = total_cost / @scale"},
		{"standalone @scale", "@scale"},
		{"@globals.name in expression", "tax = income * @globals.tax_rate"},
		{"@scale in arithmetic", "cost = price * @scale"},
		{"assignment with @globals", "result = @globals.budget"},
	}
	for _, tt := range calcTests {
		t.Run("calc:"+tt.name, func(t *testing.T) {
			blocks, err := detector.DetectBlocks(tt.source)
			if err != nil {
				t.Fatalf("DetectBlocks error: %v", err)
			}
			if len(blocks) != 1 {
				t.Fatalf("Expected 1 block, got %d", len(blocks))
			}
			if blocks[0].Type() != BlockCalculation {
				t.Errorf("Expected calculation, got %v for %q", blocks[0].Type(), tt.source)
			}
		})
	}
}

// TestLooksLikeCalculation_InFlightDirectiveReference — the LSP completion
// provider calls `LooksLikeCalculation` to decide whether a line in
// in-flight typing is calc-shape. Directive references like
// `@globals.tax_rate` complete cleanly through the lexer, but the
// in-flight form `@globals.` (user has typed the dot, hasn't typed the
// field name yet) raises a strict lexer error and returns no tokens.
// Without a fast-path, the LSP would classify it as prose and suppress
// the very completions the user is trying to invoke. This test pins the
// "directive shape admits as calc even when the lexer rejects the
// in-flight form" contract.
func TestLooksLikeCalculation_InFlightDirectiveReference(t *testing.T) {
	d := NewDetector()

	calcShape := []string{
		"@scale",
		"@globals",
		"@globals.",         // in-flight: dot typed, field pending
		"@globals.t",        // in-flight: prefix typed
		"@globals.tax_rate", // complete
		"@convert_to",
		"x = @globals.", // in-flight inside an assignment
		"x = @globals.tax_rate",
	}
	for _, line := range calcShape {
		t.Run("calc:"+line, func(t *testing.T) {
			if !d.LooksLikeCalculation(line, nil) {
				t.Errorf("LooksLikeCalculation(%q) = false, want true", line)
			}
		})
	}

	// Lines that LOOK like they might start with `@` but shouldn't admit:
	// stray `@` followed by a digit / punctuation / whitespace is prose
	// or a typo, not a directive reference. The narrow shape we admit
	// is `@<letter>` only — see `isDirectiveLeadingShape`.
	notCalcShape := []string{
		"@",
		"@ space", // trailing space, no name
		"@1",      // digit after @, not a directive
		"@-",      // punctuation after @
		"some prose with @ symbol",
	}
	for _, line := range notCalcShape {
		t.Run("not-calc:"+line, func(t *testing.T) {
			if d.LooksLikeCalculation(line, nil) {
				t.Errorf("LooksLikeCalculation(%q) = true, want false", line)
			}
		})
	}
}

// TestLooksLikeCalculationForCompletion_BareFunctionPrefix — the LSP
// completion provider needs to admit a single bare IDENTIFIER whose
// value is the prefix of a registered IDENT-callable function name.
// The strict classifier (`LooksLikeCalculation`) treats a single-IDENT
// line as prose because that shape is also a common prose word — but
// in the LSP context the user is typing the first character of a
// function call and EXPECTS autocomplete on the very first keystroke
// past the prefix length threshold.
//
// `LooksLikeCalculationForCompletion` returns true for everything
// `LooksLikeCalculation` already does, PLUS the bare-function-prefix
// case. Block-detection still uses the strict variant — this lenient
// variant is for completion classification only.
func TestLooksLikeCalculationForCompletion_BareFunctionPrefix(t *testing.T) {
	d := NewDetector()

	// Lines whose only token is an IDENT prefix of a registered
	// function name. Every registered IDENT-callable function in the
	// registry contributes — `compound`, `accumulate`, `compress`,
	// etc. — so users get autocomplete from the first character.
	functionPrefixes := []string{
		"com",        // compound, compress, …
		"comp",       // compound, compress
		"compound",   // exact match
		"acc",        // accumulate
		"accumulate", // exact match
	}
	for _, line := range functionPrefixes {
		t.Run("calc:"+line, func(t *testing.T) {
			if !d.LooksLikeCalculationForCompletion(line, nil) {
				t.Errorf("LooksLikeCalculationForCompletion(%q) = false, want true", line)
			}
		})
	}

	// Strict variant must still reject these — block detection cannot
	// promote a single bare-IDENT line to a calc block. Only the
	// completion classifier benefits from the lenient admit.
	for _, line := range functionPrefixes {
		t.Run("strict-still-rejects:"+line, func(t *testing.T) {
			if d.LooksLikeCalculation(line, nil) {
				t.Errorf("LooksLikeCalculation(%q) = true, want false (strict variant must stay conservative)", line)
			}
		})
	}

	// Lines that are NOT function-name prefixes — must still classify
	// as not-calc even under the lenient variant. The lenient variant
	// admits ONLY for shapes that match the registered function set;
	// arbitrary words remain prose.
	nonFunctionPrefixes := []string{
		"alpha",   // not a function
		"hello",   // not a function
		"xyz",     // not a function
		"some",    // not a function (multi-token "some te" was Bug B's case)
		"qrandom", // not a function
	}
	for _, line := range nonFunctionPrefixes {
		t.Run("not-calc:"+line, func(t *testing.T) {
			if d.LooksLikeCalculationForCompletion(line, nil) {
				t.Errorf("LooksLikeCalculationForCompletion(%q) = true, want false", line)
			}
		})
	}

	// Strict-variant admits flow through unchanged.
	calcShape := []string{
		"x = 5",
		"5 + 3",
		"@globals.tax",
		"sum(1, 2, 3)",
	}
	for _, line := range calcShape {
		t.Run("strict-calc-flows-through:"+line, func(t *testing.T) {
			if !d.LooksLikeCalculationForCompletion(line, nil) {
				t.Errorf("LooksLikeCalculationForCompletion(%q) = false, want true (strict variant admits)", line)
			}
		})
	}

	// Empty / whitespace-only lines remain non-calc.
	empty := []string{"", "   ", "\t"}
	for _, line := range empty {
		t.Run("not-calc-empty:"+line, func(t *testing.T) {
			if d.LooksLikeCalculationForCompletion(line, nil) {
				t.Errorf("LooksLikeCalculationForCompletion(%q) = true, want false (empty)", line)
			}
		})
	}
}

// --- Phase 4e: Regression safety net ---
// Parse all existing .cm files through DetectBlocks and record block type counts.
// This prevents detector changes from silently reclassifying existing documents.

func TestDetectorRegressionAllCMFiles(t *testing.T) {
	detector := NewDetector()

	// Expected block type counts for each .cm file.
	// Format: file path (relative to testdata/) -> {textBlocks, calcBlocks}
	type blockCounts struct {
		text int
		calc int
	}

	// Walk testdata/ to find all .cm files and verify they all parse without error.
	// Then check specific known files for stable block counts.
	testdataDir := "../../testdata"

	// Known files with expected block counts
	knownFiles := map[string]blockCounts{
		"spec/valid/documents/mixed_content.cm":    {text: 4, calc: 3},
		"spec/valid/documents/block_boundaries.cm": {text: 6, calc: 5},
	}

	// First: verify ALL .cm files parse without error
	err := filepath.Walk(testdataDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() || filepath.Ext(path) != ".cm" {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Errorf("Failed to read %s: %v", path, err)
			return nil
		}

		// Strip frontmatter before DetectBlocks (same as NewDocument does)
		source := string(data)
		_, remaining, fmErr := ParseFrontmatter(source)
		if fmErr != nil {
			// Some files may have intentionally invalid frontmatter
			remaining = source
		}

		_, detectErr := detector.DetectBlocks(remaining)
		if detectErr != nil {
			t.Errorf("DetectBlocks failed for %s: %v", path, detectErr)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("Walk error: %v", err)
	}

	// Second: verify known files have stable block type counts
	for relPath, expected := range knownFiles {
		fullPath := filepath.Join(testdataDir, relPath)
		data, err := os.ReadFile(fullPath)
		if err != nil {
			t.Errorf("Failed to read %s: %v", fullPath, err)
			continue
		}

		source := string(data)
		_, remaining, _ := ParseFrontmatter(source)

		blocks, err := detector.DetectBlocks(remaining)
		if err != nil {
			t.Errorf("DetectBlocks failed for %s: %v", relPath, err)
			continue
		}

		textCount, calcCount := 0, 0
		for _, b := range blocks {
			switch b.Type() {
			case BlockText:
				textCount++
			case BlockCalculation:
				calcCount++
			}
		}

		if textCount != expected.text || calcCount != expected.calc {
			t.Errorf("%s: expected %d text + %d calc blocks, got %d text + %d calc",
				relPath, expected.text, expected.calc, textCount, calcCount)
			for i, b := range blocks {
				t.Logf("  Block %d: type=%v lines=%d", i, b.Type(), len(b.Source()))
			}
		}
	}
}

// TestPeriodOperatorClassification — U2.5 Layer-5 gap fix.
// Pre-v2.0, bare-line `end of Q1` and `start of Q1` were silently
// classified as prose because END_OF / START_OF tokens were never
// added to the calc-line classifier. These tests pin the look-ahead
// rule: END_OF / START_OF + literal period-bearing token → calc;
// END_OF / START_OF + IDENTIFIER → prose (so common English like
// `end of the day` stays prose).
func TestPeriodOperatorClassification(t *testing.T) {
	detector := NewDetector()
	tests := []struct {
		name   string
		line   string
		isCalc bool
	}{
		// Calc — END_OF / START_OF followed by a period-bearing literal.
		{"end of Q1", "end of Q1", true},
		{"start of Q1", "start of Q1", true},
		{"end of Q4", "end of Q4", true},
		{"end of FQ1", "end of FQ1", true},
		{"end of FY2027", "end of FY2027", true},
		{"end of CY2026", "end of CY2026", true},
		{"end of this quarter", "end of this quarter", true},
		{"start of this quarter", "start of this quarter", true},
		{"end of next quarter", "end of next quarter", true},
		{"end of last fiscal year", "end of last fiscal year", true},
		{"end of this fiscal year", "end of this fiscal year", true},
		{"end of this fiscal quarter", "end of this fiscal quarter", true},
		{"end of next fiscal quarter", "end of next fiscal quarter", true},
		{"end of this month", "end of this month", true},
		{"end of this year", "end of this year", true},
		{"end of April", "end of April", true},     // bare month → DATE_LITERAL
		{"start of April", "start of April", true}, // bare month → DATE_LITERAL

		// Prose — END_OF / START_OF followed by IDENTIFIER (not period-bearing).
		// This is the critical regression guard: `end of the day` is common
		// English and must NOT be classified as a calculation.
		{"end of the day", "end of the day", false},
		{"start of the year", "start of the year", false},
		{"by the end of the day", "by the end of the day", false},

		// Existing assignment paths must still work (regression guard).
		{"x = end of Q1", "x = end of Q1", true},
		{"y = start of this fiscal year", "y = start of this fiscal year", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := detector.IsCalculation(tt.line)
			if err != nil {
				t.Fatalf("IsCalculation(%q): %v", tt.line, err)
			}
			if got != tt.isCalc {
				t.Errorf("IsCalculation(%q) = %v, want %v", tt.line, got, tt.isCalc)
			}
		})
	}
}

// TestDetector_PerSyntaxRateConversion pins the classifier's verdict for
// the NL form `<rate> per <period>` that desugars to `convert_rate`.
// Every defined time-unit name (and its aliases) parses successfully
// under the `name = <rate> per <period>` assignment shape. Variable /
// duration-value RHS also parses (resolved at runtime), so even
// unknown identifiers like `fortnight` classify as calc — the user
// gets a clear runtime diagnostic instead of a silent fallback to
// markdown.
//
// Lines are written in assignment form because the detector's
// "single bare IDENT → prose" rule treats a bare leading identifier
// like `a` as English prose unless an assignment `=` proves otherwise.
func TestDetector_PerSyntaxRateConversion(t *testing.T) {
	detector := NewDetector()

	// Calc — every defined time unit (including quarter), aliases, and
	// any bare-identifier RHS (deferred to runtime for variable / unit
	// resolution).
	calcCases := []string{
		"b = a per second",
		"b = a per minute",
		"b = a per hour",
		"b = a per day",
		"b = a per week",
		"b = a per month",
		"b = a per quarter",
		"b = a per year",
		"b = a per daily",     // alias normalizes to day
		"b = a per monthly",   // alias normalizes to month
		"b = a per quarterly", // alias normalizes to quarter
		"b = a per s",         // abbreviation
		"b = a per fortnight", // unknown name → parses, runtime errors helpfully
		"b = a per p",         // variable RHS resolved at runtime
		"b = a per 1 day",     // duration literal RHS
	}
	for _, src := range calcCases {
		t.Run("calc:"+src, func(t *testing.T) {
			got, err := detector.IsCalculation(src)
			if err != nil {
				t.Fatalf("IsCalculation(%q): %v", src, err)
			}
			if !got {
				t.Errorf("IsCalculation(%q) = false, want true (calc-shape `<rate> per <period>`)", src)
			}
		})
	}
}

func TestDetectBlocks_UnclosedFenceLinearScaling(t *testing.T) {
	// Alternating unclosed ```cm openers with 4-space-indented ``` lines must
	// not trigger O(L^2) rescans to EOF in DetectBlocks.
	const pairs = 6000 // 12,000 lines
	var sb strings.Builder
	for range pairs {
		sb.WriteString("```cm\n    ```\n")
	}
	source := sb.String()

	detector := NewDetector()
	start := time.Now()
	blocks, err := detector.DetectBlocks(source)
	elapsed := time.Since(start)
	if err != nil {
		t.Fatalf("DetectBlocks() error = %v", err)
	}
	if len(blocks) != 1 || blocks[0].Type() != BlockText {
		t.Fatalf("expected 1 text block, got %d blocks", len(blocks))
	}
	if gotLines := len(blocks[0].Source()); gotLines != pairs*2 {
		t.Fatalf("expected %d source lines in text block, got %d", pairs*2, gotLines)
	}
	if elapsed > 100*time.Millisecond {
		t.Fatalf("DetectBlocks took %v for %d alternating unclosed fence lines (want <= 100ms, indicates quadratic scan)", elapsed, pairs*2)
	}
}

func TestDetectBlocks_UnclosedLongFenceBeforeShortClosedFence(t *testing.T) {
	// An unclosed 4-backtick cm fence followed by a 4-space-indented 4-backtick
	// line (which closes markdown fence mode) and then a valid 3-backtick cm
	// fence must still detect the second fence as a calculation block.
	source := strings.Join([]string{
		"````cm",
		"    ````",
		"```cm",
		"x = 42",
		"```",
		"~~~~cm",
		"    ~~~~",
		"~~~cm",
		"y = x + 1",
		"~~~",
	}, "\n")

	detector := NewDetector()
	blocks, err := detector.DetectBlocks(source)
	if err != nil {
		t.Fatalf("DetectBlocks() error = %v", err)
	}

	var calcCount int
	for _, b := range blocks {
		if b.Type() == BlockCalculation {
			calcCount++
		}
	}
	if calcCount != 2 {
		t.Fatalf("expected 2 fenced CalcBlocks, got %d (total blocks: %d)", calcCount, len(blocks))
	}
}
