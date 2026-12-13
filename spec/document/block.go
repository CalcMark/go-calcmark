// Package document defines the CalcMark document structure with blocks.
//
// A CalcMark document consists of blocks:
// - CalcBlock: 1+ consecutive calculation lines (like Jupyter code cell)
// - TextBlock: markdown text (like Jupyter markdown cell)
//
// Block boundaries:
// - 2 consecutive empty lines (\n\n\n) = hard boundary between blocks
// - 1 empty line (\n\n) = soft boundary (stays within current block)
package document

import (
	"strings"

	"github.com/CalcMark/go-calcmark/v2/spec/ast"
	"github.com/CalcMark/go-calcmark/v2/spec/types"
)

// BlockType identifies the type of block.
type BlockType int

const (
	// BlockCalculation represents consecutive calculation lines.
	BlockCalculation BlockType = iota
	// BlockText represents markdown text.
	BlockText
)

func (bt BlockType) String() string {
	switch bt {
	case BlockCalculation:
		return "Calculation"
	case BlockText:
		return "Text"
	default:
		return "Unknown"
	}
}

// Block represents a content block in a CalcMark document.
type Block interface {
	// Type returns the block type.
	Type() BlockType

	// Source returns the raw source lines.
	Source() []string

	// IsDirty returns true if the block needs re-evaluation/rendering.
	IsDirty() bool

	// SetDirty marks the block as needing update.
	SetDirty(bool)
}

// CalcBlock represents one or more consecutive calculation lines.
// Like a Jupyter code cell.
type CalcBlock struct {
	source         []string     // Raw source lines
	statements     []ast.Node   // Parsed AST nodes (one per line)
	lastValue      types.Type   // Value of last statement
	results        []types.Type // All statement results (for inline display)
	variables      []string     // Variables defined in this block
	dependencies   []string     // Variables referenced from other blocks
	unitNameRefs   []string     // Unit symbols that read a variable when one has that name ("20 / s", "3x")
	err            error        // Evaluation error (legacy, prefer diagnostics)
	diagnostics    []Diagnostic // Structured errors with position info
	scaleExempt    []bool       // Per-statement: true if statement references @scale
	convertApplied []bool       // Per-statement: true if convert_to actually changed the unit
	fenced         bool         // Came from a ```cm / ```calcmark fence: every line is calc
	dirty          bool
}

// NewCalcBlock creates a new calculation block.
func NewCalcBlock(source []string) *CalcBlock {
	return &CalcBlock{
		source:       source,
		statements:   make([]ast.Node, 0, len(source)),
		variables:    []string{},
		dependencies: []string{},
		dirty:        true,
	}
}

// NewFencedCalcBlock creates a calculation block for the content of a
// ```cm or ```calcmark fence. Its source excludes the fence lines.
func NewFencedCalcBlock(source []string) *CalcBlock {
	cb := NewCalcBlock(source)
	cb.fenced = true
	return cb
}

// IsFenced reports whether the block is the content of a cm fence. Every
// line of a fenced block is calc, so a line that does not parse is an
// error rather than prose.
func (cb *CalcBlock) IsFenced() bool {
	return cb.fenced
}

func (cb *CalcBlock) Type() BlockType {
	return BlockCalculation
}

func (cb *CalcBlock) Source() []string {
	return cb.source
}

func (cb *CalcBlock) IsDirty() bool {
	return cb.dirty
}

func (cb *CalcBlock) SetDirty(dirty bool) {
	cb.dirty = dirty
}

// LastValue returns the value of the last statement in the block.
func (cb *CalcBlock) LastValue() types.Type {
	return cb.lastValue
}

// SetLastValue sets the last evaluated value.
func (cb *CalcBlock) SetLastValue(val types.Type) {
	cb.lastValue = val
}

// Results returns all per-statement evaluation results.
func (cb *CalcBlock) Results() []types.Type {
	return cb.results
}

// SetResults sets the per-statement evaluation results.
func (cb *CalcBlock) SetResults(results []types.Type) {
	cb.results = results
}

// Statements returns the parsed AST nodes.
func (cb *CalcBlock) Statements() []ast.Node {
	return cb.statements
}

// SetStatements sets the parsed AST nodes.
func (cb *CalcBlock) SetStatements(stmts []ast.Node) {
	cb.statements = stmts
}

// Variables returns variables defined in this block.
func (cb *CalcBlock) Variables() []string {
	return cb.variables
}

// SetVariables sets the variables defined in this block.
func (cb *CalcBlock) SetVariables(vars []string) {
	cb.variables = vars
}

// Dependencies returns variables referenced from other blocks.
func (cb *CalcBlock) Dependencies() []string {
	return cb.dependencies
}

// SetDependencies sets the dependencies.
func (cb *CalcBlock) SetDependencies(deps []string) {
	cb.dependencies = deps
}

// UnitNameRefs returns the unit symbols in this block that the interpreter
// reads as a variable when a variable with that name exists. They are not
// Dependencies (most never name a variable) but link the dependency graph
// when an earlier block defines one.
func (cb *CalcBlock) UnitNameRefs() []string {
	return cb.unitNameRefs
}

// SetUnitNameRefs sets the unit symbols that may name a variable.
func (cb *CalcBlock) SetUnitNameRefs(names []string) {
	cb.unitNameRefs = names
}

// Error returns any evaluation error.
func (cb *CalcBlock) Error() error {
	return cb.err
}

// SetError sets the evaluation error.
func (cb *CalcBlock) SetError(err error) {
	cb.err = err
}

// Diagnostics returns structured errors/warnings with position info.
func (cb *CalcBlock) Diagnostics() []Diagnostic {
	return cb.diagnostics
}

// SetDiagnostics sets the structured diagnostics for this block.
func (cb *CalcBlock) SetDiagnostics(diags []Diagnostic) {
	cb.diagnostics = diags
}

// AddDiagnostic adds a single diagnostic to this block.
func (cb *CalcBlock) AddDiagnostic(diag Diagnostic) {
	cb.diagnostics = append(cb.diagnostics, diag)
}

// ClearDiagnostics removes all diagnostics from this block.
func (cb *CalcBlock) ClearDiagnostics() {
	cb.diagnostics = nil
}

// ScaleExempt returns the per-statement scale exemption flags.
// A true value at index i means statement i references @scale and should
// not be scaled (to prevent double-scaling).
func (cb *CalcBlock) ScaleExempt() []bool {
	return cb.scaleExempt
}

// SetScaleExempt sets the per-statement scale exemption flags.
func (cb *CalcBlock) SetScaleExempt(exempt []bool) {
	cb.scaleExempt = exempt
}

// ConvertApplied returns the per-statement conversion flags.
// A true value at index i means convert_to actually changed the unit
// for statement i (detected by comparing units before and after Apply).
func (cb *CalcBlock) ConvertApplied() []bool {
	return cb.convertApplied
}

// SetConvertApplied sets the per-statement conversion flags.
func (cb *CalcBlock) SetConvertApplied(applied []bool) {
	cb.convertApplied = applied
}

// TextBlock represents markdown text.
// Like a Jupyter markdown cell.
type TextBlock struct {
	source                 []string     // Raw source lines (immutable after creation)
	interpolatedSource     []string     // Post-interpolation lines (nil = no interpolation)
	interpolatedHTMLSource []string     // Sentinel-wrapped lines for HTML rendering (nil = use interpolatedSource)
	html                   string       // Rendered HTML
	diagnostics            []Diagnostic // Warnings (e.g., reserved keyword used as variable name)
	fenceDelimiter         bool         // The opening or closing line of a cm fence
	dirty                  bool
}

// NewTextBlock creates a new text block.
func NewTextBlock(source []string) *TextBlock {
	return &TextBlock{
		source: source,
		dirty:  true,
	}
}

// NewFenceDelimiterBlock creates the one-line text block that holds the
// opening (```cm) or closing (```) line of a cm fence. Keeping the
// delimiters in blocks keeps every source line in exactly one block.
func NewFenceDelimiterBlock(line string) *TextBlock {
	tb := NewTextBlock([]string{line})
	tb.fenceDelimiter = true
	return tb
}

// IsFenceDelimiter reports whether the block is a cm fence's opening or
// closing line. Renderers skip it: the fenced calc block stands alone.
func (tb *TextBlock) IsFenceDelimiter() bool {
	return tb.fenceDelimiter
}

func (tb *TextBlock) Type() BlockType {
	return BlockText
}

func (tb *TextBlock) Source() []string {
	return tb.source
}

func (tb *TextBlock) IsDirty() bool {
	return tb.dirty
}

func (tb *TextBlock) SetDirty(dirty bool) {
	tb.dirty = dirty
}

// HTML returns the rendered HTML.
func (tb *TextBlock) HTML() string {
	return tb.html
}

// SetHTML sets the rendered HTML.
func (tb *TextBlock) SetHTML(html string) {
	tb.html = html
}

// SourceText returns source as a single string.
func (tb *TextBlock) SourceText() string {
	return strings.Join(tb.source, "\n")
}

// InterpolatedSource returns interpolated lines if set, otherwise raw source.
// All output consumers should call this instead of Source() for display.
func (tb *TextBlock) InterpolatedSource() []string {
	if tb.interpolatedSource != nil {
		return tb.interpolatedSource
	}
	return tb.source
}

// SetInterpolatedSource stores the post-interpolation lines.
func (tb *TextBlock) SetInterpolatedSource(lines []string) {
	tb.interpolatedSource = lines
}

// ClearInterpolatedSource resets interpolation (e.g., when source changes).
func (tb *TextBlock) ClearInterpolatedSource() {
	tb.interpolatedSource = nil
	tb.interpolatedHTMLSource = nil
}

// InterpolatedSourceText returns interpolated source as a single string.
func (tb *TextBlock) InterpolatedSourceText() string {
	return strings.Join(tb.InterpolatedSource(), "\n")
}

// SetInterpolatedHTMLSource stores sentinel-wrapped lines for HTML rendering.
func (tb *TextBlock) SetInterpolatedHTMLSource(lines []string) {
	tb.interpolatedHTMLSource = lines
}

// InterpolatedHTMLSourceText returns the sentinel-wrapped source for HTML rendering.
// Falls back to InterpolatedSourceText() when no HTML-specific source is set.
func (tb *TextBlock) InterpolatedHTMLSourceText() string {
	if tb.interpolatedHTMLSource != nil {
		return strings.Join(tb.interpolatedHTMLSource, "\n")
	}
	return tb.InterpolatedSourceText()
}

// Diagnostics returns warnings for this text block.
func (tb *TextBlock) Diagnostics() []Diagnostic {
	return tb.diagnostics
}

// AddDiagnostic adds a single diagnostic to this text block.
func (tb *TextBlock) AddDiagnostic(diag Diagnostic) {
	tb.diagnostics = append(tb.diagnostics, diag)
}

// ClearDiagnostics removes all diagnostics from this text block.
func (tb *TextBlock) ClearDiagnostics() {
	tb.diagnostics = nil
}
