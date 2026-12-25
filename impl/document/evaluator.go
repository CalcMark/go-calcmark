package document

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/CalcMark/go-calcmark/v2/format/display"
	"github.com/CalcMark/go-calcmark/v2/impl/interpreter"
	"github.com/CalcMark/go-calcmark/v2/spec/ast"
	"github.com/CalcMark/go-calcmark/v2/spec/document"
	"github.com/CalcMark/go-calcmark/v2/spec/parser"
	"github.com/CalcMark/go-calcmark/v2/spec/semantic"
	"github.com/CalcMark/go-calcmark/v2/spec/transform"
	"github.com/CalcMark/go-calcmark/v2/spec/types"
	"github.com/shopspring/decimal"
)

// ErrPartialEvaluation is returned when evaluation continued past errors.
// Callers can check errors.Is(err, ErrPartialEvaluation) to distinguish
// partial evaluation (some blocks failed) from total failure.
var ErrPartialEvaluation = errors.New("partial evaluation: one or more blocks had errors")

// Diagnostic codes for error recovery.
const (
	diagCodeCascadingError = "cascading_error"
)

// NewDirectiveResolver creates an interpreter.DirectiveResolver that adapts
// *document.Frontmatter for @directive resolution. Used by both the document
// evaluator and the top-level Eval API.
func NewDirectiveResolver(fm *document.Frontmatter) interpreter.DirectiveResolver {
	return &frontmatterDirectiveResolver{fm: fm}
}

// toFYLabelMode bridges the document layer's CalendarYearOffset enum
// to the types layer's FYLabelMode. Kept narrow so the document
// package doesn't import the types package's mode constants directly
// at every call site.
func toFYLabelMode(off document.CalendarYearOffset) types.FYLabelMode {
	if off == document.CalendarYearOffsetAfter {
		return types.FYLabelByStartYear
	}
	return types.FYLabelByEndYear
}

type cachedGlobal struct {
	raw string
	val types.Type
}

type frontmatterDirectiveResolver struct {
	fm    *document.Frontmatter
	cache map[string]cachedGlobal
}

func (r *frontmatterDirectiveResolver) ScaleFactor() (decimal.Decimal, bool) {
	if r.fm == nil || r.fm.Scale == nil {
		return decimal.Zero, false
	}
	return r.fm.Scale.Factor, true
}

func (r *frontmatterDirectiveResolver) ResolveGlobal(name string) (types.Type, bool, error) {
	if r.fm == nil || r.fm.Globals == nil {
		return nil, false, nil
	}
	exprStr, ok := r.fm.Globals[name]
	if !ok {
		return nil, false, nil
	}
	if cached, hit := r.cache[name]; hit && cached.raw == exprStr {
		return cached.val, true, nil
	}
	parsed, err := document.ParseGlobals(map[string]string{name: exprStr})
	if err != nil {
		return nil, false, err
	}
	val := parsed.Values[name]
	if r.cache == nil {
		r.cache = make(map[string]cachedGlobal, len(r.fm.Globals))
	}
	r.cache[name] = cachedGlobal{raw: exprStr, val: val}
	return val, true, nil
}

// Evaluator evaluates CalcMark documents using the interpreter.
// This lives in impl/ because it performs execution, not just validation.
type Evaluator struct {
	env              *interpreter.Environment
	diagnostics      []BlockDiagnostic
	displayFormatter *display.Formatter
}

// NewEvaluator creates a new document evaluator.
func NewEvaluator() *Evaluator {
	return &Evaluator{
		env: interpreter.NewEnvironment(),
	}
}

// SetDisplayFormatter sets the display formatter used for {{var}} interpolation
// in TextBlocks. If not set, a default en-US formatter is used.
func (e *Evaluator) SetDisplayFormatter(df display.Formatter) {
	e.displayFormatter = &df
}

// getDisplayFormatter returns the configured display formatter or a default.
func (e *Evaluator) getDisplayFormatter() display.Formatter {
	if e.displayFormatter != nil {
		return *e.displayFormatter
	}
	return display.DefaultFormatter()
}

// GetDisplayFormatter returns the evaluator's display formatter for use by output formatters.
// After Evaluate(), this includes measurement conventions wired from frontmatter.
func (e *Evaluator) GetDisplayFormatter() display.Formatter {
	return e.getDisplayFormatter()
}

// Evaluate evaluates all blocks in the document in dependency order.
// CalcBlocks are evaluated top-down with accumulated environment.
// TextBlocks are checked for lines that look like failed calculations.
//
// Returns an error if any CalcBlock fails to evaluate.
// Use Diagnostics() to get warnings about TextBlocks with likely calculation errors.
func (e *Evaluator) Evaluate(doc *document.Document) error {
	return e.EvaluateContext(context.Background(), doc)
}

// EvaluateContext is Evaluate that stops before the next statement or block
// once ctx is done, returning ctx.Err(). Blocks it did not reach keep the
// results they had.
func (e *Evaluator) EvaluateContext(ctx context.Context, doc *document.Document) error {
	// Reset environment and diagnostics for clean evaluation
	e.env = interpreter.NewEnvironment()
	e.diagnostics = nil

	// Apply frontmatter (exchange rates, globals) to environment before evaluation
	if err := doc.ApplyFrontmatter(e.env); err != nil {
		return fmt.Errorf("frontmatter: %w", err)
	}

	// Wire measurement conventions into the display formatter for strict annotation.
	// Default: strict=true (annotate bare ambiguous units like "oz" → "us oz").
	if fm := doc.GetFrontmatter(); fm != nil && fm.Measurement != nil {
		strict := true // default
		if fm.Measurement.Strict != nil {
			strict = *fm.Measurement.Strict
		}
		df := e.getDisplayFormatter()
		df.SetMeasurement(&fm.Measurement.MeasurementConfig, strict)
		e.displayFormatter = &df
	}

	// Evaluate blocks in document order (top-down).
	// Continue past block errors to collect all diagnostics across the document.
	var hasErrors bool
	seenTables := make(map[string]bool)
	pass := newEvalPassState(doc)
	for _, node := range doc.GetBlocks() {
		if err := ctx.Err(); err != nil {
			return err
		}
		lineOff := pass.lineOffset(doc, node.ID)
		switch block := node.Block.(type) {
		case *document.CalcBlock:
			// Pass doc so @global/@exchange update frontmatter
			if err := e.evaluateCalcBlockWithPass(ctx, node.ID, block, doc, pass); err != nil {
				if isCanceled(err) {
					return err
				}
				hasErrors = true
			}
		case *document.TextBlock:
			// Check TextBlocks for lines that look like failed calculations
			e.checkTextBlockForLikelyCalculations(doc, node.ID, block, lineOff)
			// Register named tables so calc blocks below can read them (#118).
			extractNamedTables(node.ID, block, e.env, seenTables, lineOff)
			if hasErrorDiagnostic(block.Diagnostics()) {
				hasErrors = true
			}
		}
	}

	// Apply scale/convert_to transforms to all block results
	if !applyTransforms(doc, nil, pass.lineOffsets) {
		hasErrors = true
	}

	// Resolve {{var}} tags in TextBlocks against the final environment
	interpolateTextBlocksWithOffsets(doc, e.env.GetAllVariables(), e.getDisplayFormatter(), pass.lineOffsets)

	if hasErrors {
		return ErrPartialEvaluation
	}
	return nil
}

// isCanceled reports whether err says evaluation was stopped, as opposed to
// a problem in the document.
func isCanceled(err error) bool {
	return errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}

// Diagnostics returns warnings and errors collected during evaluation.
// This includes warnings about TextBlock lines that look like failed calculations.
func (e *Evaluator) Diagnostics() []BlockDiagnostic {
	return e.diagnostics
}

// GetEnvironment returns the interpreter's environment.
// Useful for accessing current variable values.
func (e *Evaluator) GetEnvironment() *interpreter.Environment {
	return e.env
}

// checkTextBlockForLikelyCalculations scans a TextBlock for lines that
// appear to be intended calculations but failed to parse. Code blocks in
// other languages are samples and are skipped.
// Diagnostics are stored both on the TextBlock (for TUI/LSP consumption)
// and on the evaluator (for backwards compatibility with evaluator.Diagnostics()).
//
// lineOff is the block's document-absolute line offset, so each warning
// carries the document line it is about (DocLine) for the LSP.
func (e *Evaluator) checkTextBlockForLikelyCalculations(doc *document.Document, blockID string, block *document.TextBlock, lineOff int) {
	block.ClearDiagnostics()
	e.addShorthandHints(doc, blockID, block, lineOff)
	inSample := document.OtherLanguageLines(block.Source())
	for i, line := range block.Source() {
		if inSample[i] {
			continue
		}
		if target, ok := hyphenatedAssignment(line); ok {
			e.addHyphenatedNameWarning(blockID, block, line, i+1, lineOff, target)
			continue
		}
		if pair, ok := unitOnPlainName(line, e.isPlainNumber, e.env.DeclaresCurrency); ok {
			e.addUnitOnNameWarning(blockID, block, line, i+1, lineOff, pair)
			continue
		}
		if lv, ok := labelValue(line); ok {
			e.addLabelValueWarning(blockID, block, line, i+1, lineOff, lv)
			continue
		}
		isLikely, parseErr := looksLikeFailedCalculation(line)
		if isLikely {
			msg, detailed := reservedKeywordDiagnostic(line)
			if msg == "" {
				msg, detailed = notCalculatedMessage(line, parseErr)
			}
			diag := BlockDiagnostic{
				BlockID:  blockID,
				Line:     i + 1, // 1-indexed
				Severity: Warning,
				Code:     DiagLikelyCalculation,
				Message:  msg,
				Source:   line,
			}
			e.diagnostics = append(e.diagnostics, diag)
			block.AddDiagnostic(document.Diagnostic{
				BlockID:  blockID,
				Severity: "warning",
				Code:     DiagLikelyCalculation,
				Message:  msg,
				Detailed: detailed,
				Line:     i + 1,
				DocLine:  i + 1 + lineOff,
			})
		}
	}
}

// addHyphenatedNameWarning records the hyphenated-name warning for one
// prose line. line is 1-indexed within the block.
func (e *Evaluator) addHyphenatedNameWarning(blockID string, block *document.TextBlock, source string, line, lineOff int, target HyphenatedTarget) {
	msg, detailed := hyphenatedNameMessage(target)
	e.diagnostics = append(e.diagnostics, BlockDiagnostic{
		BlockID:  blockID,
		Line:     line,
		Severity: Warning,
		Code:     DiagHyphenatedName,
		Message:  msg,
		Source:   source,
	})
	block.AddDiagnostic(document.Diagnostic{
		BlockID:   blockID,
		Severity:  "warning",
		Code:      DiagHyphenatedName,
		Message:   msg,
		Detailed:  detailed,
		Line:      line,
		Column:    target.Column,
		EndColumn: target.EndColumn,
		DocLine:   line + lineOff,
		EndLine:   line + lineOff,
	})
}

// isPlainNumber reports whether name is a variable defined so far whose
// value is a plain number (no unit).
func (e *Evaluator) isPlainNumber(name string) bool {
	return plainNumberIn(e.env)(name)
}

// plainNumberIn reports, for a name, whether env holds a plain number
// (no unit) under it.
func plainNumberIn(env *interpreter.Environment) func(string) bool {
	return func(name string) bool {
		v, ok := env.Get(name)
		if !ok {
			return false
		}
		_, isNumber := v.(*types.Number)
		return isNumber
	}
}

// addUnitOnNameWarning records the unit-on-name warning for one prose
// line. line is 1-indexed within the block.
func (e *Evaluator) addUnitOnNameWarning(blockID string, block *document.TextBlock, source string, line, lineOff int, pair UnitOnName) {
	msg, detailed := unitOnNameMessage(pair)
	e.diagnostics = append(e.diagnostics, BlockDiagnostic{
		BlockID:  blockID,
		Line:     line,
		Severity: Warning,
		Code:     DiagUnitOnName,
		Message:  msg,
		Source:   source,
	})
	block.AddDiagnostic(document.Diagnostic{
		BlockID:   blockID,
		Severity:  "warning",
		Code:      DiagUnitOnName,
		Message:   msg,
		Detailed:  detailed,
		Line:      line,
		Column:    pair.Column,
		EndColumn: pair.EndColumn,
		DocLine:   line + lineOff,
		EndLine:   line + lineOff,
	})
}

// addLabelValueWarning records the label-and-amount warning for one
// prose line. line is 1-indexed within the block.
func (e *Evaluator) addLabelValueWarning(blockID string, block *document.TextBlock, source string, line, lineOff int, lv LabelValue) {
	msg, detailed := labelValueMessage(lv)
	e.diagnostics = append(e.diagnostics, BlockDiagnostic{
		BlockID:  blockID,
		Line:     line,
		Severity: Warning,
		Code:     DiagLabelValue,
		Message:  msg,
		Source:   source,
	})
	block.AddDiagnostic(document.Diagnostic{
		BlockID:   blockID,
		Severity:  "warning",
		Code:      DiagLabelValue,
		Message:   msg,
		Detailed:  detailed,
		Line:      line,
		Column:    lv.Column,
		EndColumn: lv.EndColumn,
		DocLine:   line + lineOff,
		EndLine:   line + lineOff,
	})
}

// EvaluateBlock evaluates a single block and re-evaluates all blocks for reactive semantics.
// This is the simple API for REPL usage where full consistency is needed.
//
// For WYSIWYG editors that need surgical updates, use EvaluateAffectedBlocks instead
// with the AffectedBlockIDs from InsertBlock/ReplaceBlockSource.
func (e *Evaluator) EvaluateBlock(doc *document.Document, blockID string) error {
	// Find the block to verify it exists
	_, ok := doc.GetBlock(blockID)
	if !ok {
		return fmt.Errorf("block not found: %s", blockID)
	}

	// PASS 1: Evaluate all blocks to collect final variable values.
	// This builds the environment with all variable assignments.
	// We track defined variables across all blocks to detect redefinitions.
	// Continue past block errors to collect all diagnostics.
	e.env = interpreter.NewEnvironment()
	allDefinedVars := make(map[string]bool)
	nonRecoverableBlocks := make(map[string]bool) // blocks with parse/redefinition errors (skip in pass 2)
	var hasErrors bool
	seenTables := make(map[string]bool)
	pass := newEvalPassState(doc)

	for _, node := range doc.GetBlocks() {
		if tb, ok := node.Block.(*document.TextBlock); ok {
			lineOff := pass.lineOffset(doc, node.ID)
			// Named tables register in pass 1 so both passes see them (#118).
			e.checkTextBlockForLikelyCalculations(doc, node.ID, tb, lineOff)
			extractNamedTables(node.ID, tb, e.env, seenTables, lineOff)
			if hasErrorDiagnostic(tb.Diagnostics()) {
				hasErrors = true
			}
			continue
		}
		if cb, ok := node.Block.(*document.CalcBlock); ok {
			// Before evaluation, check if this block would redefine any variables
			// Parse to extract variable assignments
			source := strings.Join(cb.Source(), "\n")
			if !strings.HasSuffix(source, "\n") {
				source += "\n"
			}
			// Per-line parse errors are recoverable: the block's clean
			// statements still evaluate (and are reported) in both passes.
			stmts, fatalErr := parser.ParseStatements(source)
			if fatalErr != nil {
				cb.SetError(fatalErr)
				hasErrors = true
				nonRecoverableBlocks[node.ID] = true
				continue
			}
			nodes := parsedNodes(stmts)

			// Extract variables that THIS execution will define
			currentlyDefining := make([]string, 0)
			for _, astNode := range nodes {
				if assign, ok := astNode.(*ast.Assignment); ok {
					currentlyDefining = append(currentlyDefining, assign.Name)
				}
			}

			// Check for redefinitions: if a variable is in allDefinedVars
			// and this block hasn't been successfully evaluated yet (dirty or no results),
			// it's a NEW definition that conflicts with a definition in another block.
			// If the block HAS been evaluated (has results), we allow re-evaluation of
			// the same variables it defined before.
			hasBeenEvaluated := len(cb.Results()) > 0 && !cb.IsDirty()
			var previouslyDefinedSet map[string]struct{}
			if hasBeenEvaluated {
				previouslyDefinedSet = stringSet(cb.Variables())
			}

			blockHasRedefError := false
			for _, varName := range currentlyDefining {
				// Skip if this block previously defined this variable
				if _, ok := previouslyDefinedSet[varName]; ok {
					continue
				}
				// Check for conflict with other blocks
				if allDefinedVars[varName] {
					redefErr := fmt.Errorf("variable_redefinition: variable '%s' is already defined", varName)
					cb.SetError(redefErr)
					cb.AddDiagnostic(document.Diagnostic{
						Severity: "error",
						Code:     "variable_redefinition",
						Message:  redefErr.Error(),
					})
					// Mark only the conflicting variable as errored;
					// non-conflicting variables in this block will be evaluated
					// normally if the block proceeds (or marked errored individually
					// if evaluation fails for other reasons).
					e.env.SetError(varName, redefErr)
					hasErrors = true
					blockHasRedefError = true
					break
				}
			}
			if blockHasRedefError {
				nonRecoverableBlocks[node.ID] = true
				// Still track variables as defined for downstream redefinition checks
				for _, varName := range currentlyDefining {
					allDefinedVars[varName] = true
				}
				continue
			}

			// Now evaluate the block
			if err := e.evaluateCalcBlockWithPass(context.Background(), node.ID, cb, doc, pass); err != nil {
				hasErrors = true
			}

			// Mark variables as defined (includes errored vars from evaluation)
			for _, varName := range cb.Variables() {
				allDefinedVars[varName] = true
			}
			// Also mark variables extracted from AST (for blocks that partially failed)
			for _, varName := range currentlyDefining {
				allDefinedVars[varName] = true
			}
		}
	}

	// Snapshot the final environment state
	// This has the LAST value for each variable (e.g., a=20 from block 3)
	finalEnv := e.env.Clone()

	// Find which block has the LAST definition of each variable
	// These are the "authoritative" assignments that shouldn't be overwritten
	lastDefBlock := make(map[string]string) // varName -> blockID
	for _, node := range doc.GetBlocks() {
		if cb, ok := node.Block.(*document.CalcBlock); ok {
			for _, varName := range cb.Variables() {
				lastDefBlock[varName] = node.ID
			}
		}
	}

	// PASS 2: Re-evaluate each block using the final variable values.
	// Only allow a block to SET a variable if it's the last definition.
	// This ensures earlier definitions (like a=10) don't overwrite later ones (a=20).
	// Continue past block errors to collect all diagnostics.
	reactiveEnv := finalEnv.Clone()

	for _, node := range doc.GetBlocks() {
		if cb, ok := node.Block.(*document.CalcBlock); ok {
			// Skip blocks with non-recoverable errors from pass 1 (parse/redefinition).
			// These cannot succeed in pass 2 regardless of the environment state.
			// Runtime errors (e.g., forward references that failed in pass 1) should be
			// retried in pass 2 since the reactive env now has all variable values.
			if nonRecoverableBlocks[node.ID] {
				continue
			}
			if err := e.evaluateCalcBlockSelective(node.ID, cb, reactiveEnv, lastDefBlock, doc, pass); err != nil {
				hasErrors = true
			}
		}
	}

	// Store reactive environment for variable lookups
	e.env = reactiveEnv

	// Apply scale/convert_to transforms to all block results
	if !applyTransforms(doc, nil, pass.lineOffsets) {
		hasErrors = true
	}

	// Resolve {{var}} tags in TextBlocks against the final environment
	interpolateTextBlocksWithOffsets(doc, e.env.GetAllVariables(), e.getDisplayFormatter(), pass.lineOffsets)

	if hasErrors {
		return ErrPartialEvaluation
	}
	return nil
}

// EvaluateAffectedBlocks efficiently re-evaluates only the specified blocks.
// This is the surgical API for WYSIWYG editors that need minimal updates.
//
// Usage:
//
//	result, _ := doc.InsertBlock(afterID, BlockCalculation, source)
//	orderedBlocks := doc.GetBlocksInDependencyOrder(result.AffectedBlockIDs)
//	eval.EvaluateAffectedBlocks(doc, orderedBlocks)
//
// The blocks should be in dependency order (use GetBlocksInDependencyOrder).
// The environment is NOT reset - it maintains accumulated state from previous evaluations.
func (e *Evaluator) EvaluateAffectedBlocks(doc *document.Document, blockIDs []string) error {
	var hasErrors bool
	pass := newEvalPassState(doc)
	for _, blockID := range blockIDs {
		node, ok := doc.GetBlock(blockID)
		if !ok {
			continue // Skip missing blocks
		}

		switch b := node.Block.(type) {
		case *document.CalcBlock:
			if err := e.evaluateCalcBlock(blockID, b); err != nil {
				hasErrors = true
			}
		case *document.TextBlock:
			lineOff := pass.lineOffset(doc, blockID)
			// An edited text block may have changed a named table; re-register
			// it so dependent calc blocks (evaluated after it in dependency
			// order) read fresh data (#118). No duplicate check: this is the
			// block's own table being refreshed.
			e.checkTextBlockForLikelyCalculations(doc, blockID, b, lineOff)
			extractNamedTables(blockID, b, e.env, nil, lineOff)
			if hasErrorDiagnostic(b.Diagnostics()) {
				hasErrors = true
			}
		}
	}

	// Only transform affected blocks — other blocks already hold
	// transformed results from the previous full evaluation.
	if !applyTransforms(doc, blockIDs, pass.lineOffsets) {
		hasErrors = true
	}

	// Re-run interpolation on all TextBlocks — variable values may have changed.
	interpolateTextBlocksWithOffsets(doc, e.env.GetAllVariables(), e.getDisplayFormatter(), pass.lineOffsets)

	if hasErrors {
		return ErrPartialEvaluation
	}
	return nil
}

// evaluateCalcBlockSelective evaluates a CalcBlock, but only updates the environment
// for variables where this block is the authoritative (last) definition.
// This ensures reactive semantics: later assignments "win" over earlier ones.
func (e *Evaluator) evaluateCalcBlockSelective(blockID string, block *document.CalcBlock, env *interpreter.Environment, lastDefBlock map[string]string, doc *document.Document, pass *evalPassState) error {
	// Clear previous errors and diagnostics
	block.SetError(nil)
	block.ClearDiagnostics()

	// Compute line offset for document-absolute line numbers in diagnostics
	var lineOff int
	if doc != nil {
		lineOff = pass.lineOffset(doc, blockID)
	}

	// 1. Parse source to AST
	source := strings.Join(block.Source(), "\n")
	if !strings.HasSuffix(source, "\n") {
		source += "\n"
	}

	// Parse with per-line recovery: a line that does not parse (say
	// `100 /` while the user is still typing) gets a parse_error and no
	// value, and every other statement in the block still evaluates.
	stmts, err := parser.ParseStatements(source)
	if err != nil {
		// Only whole-source failures (security limits) land here.
		block.SetError(err)
		return err
	}
	nodes := parsedNodes(stmts)
	parseErr := recordParseErrors(block, stmts, lineOff)

	// Store parsed AST, one entry per statement (nil where a line did
	// not parse) so it stays index-aligned with Results().
	block.SetStatements(statementNodes(stmts))

	// 2. Semantic check with the provided environment
	checker := semantic.NewChecker()

	// The checker sees the interpreter's environment,
	// but EXCLUDES variables that were PREVIOUSLY successfully evaluated in THIS block
	// to avoid false redefinition errors during incremental re-evaluation.
	// If the block's source has changed to define NEW variables, those WILL be checked.
	checker.GetEnvironment().SetOuter(definedBefore{env: env, except: stringSet(block.Variables())})

	// Provide frontmatter context for @directive validation
	if doc != nil {
		checker.SetFrontmatter(doc.GetFrontmatter())
		checker.SetLineOffset(lineOff)
	}

	diagnostics := checker.Check(nodes)
	if doc != nil {
		explainDefinedBelowWithCache(diagnostics, doc, lineOff, pass.firstDefsPtr())
	}

	// Collect ALL semantic errors (not just the first) so every
	// redefinition or type error in the block gets a diagnostic.
	semErrs := recordSemanticErrors(block, diagnostics, lineOff)
	if semErrs.first != nil {
		block.SetError(semErrs.first)
	}

	// 3. Interpret with a COPY of the environment, statement by statement.
	// Failed statements get nil placeholders to maintain 1:1 alignment with nodes.
	evalEnv := env.Clone()
	interp := interpreter.NewInterpreterWithEnv(evalEnv)
	// Translate the parser's block-relative AST line numbers to
	// doc-absolute 0-indexed lines so `definedLines` recorded in the
	// environment compares directly against the LSP's cursor position.
	interp.SetLineOffset(lineOff)
	if doc != nil {
		configureFromFrontmatter(interp, doc.GetFrontmatter())
	}
	results := make([]types.Type, 0, len(stmts))
	var firstErr error
	hadErrors := parseErr != nil

	for _, stmt := range stmts {
		// Lines that did not parse keep their slot with no value.
		if stmt.Err != nil {
			results = append(results, nil)
			explainUnitOnName(block, stmt.Err.Line, evalEnv)
			explainGlobalAssignment(block, stmt.Err.Line, doc)
			continue
		}
		node := stmt.Node
		// Statements the checker rejected are skipped, not run
		// (go-calcmark#113): their variable is marked errored so later
		// references cascade, and the clean statements around them still
		// evaluate so their values and runtime errors are visible.
		if semErrs.skips(node) {
			results = append(results, nil)
			hadErrors = true
			if assign, ok := node.(*ast.Assignment); ok {
				evalEnv.SetError(assign.Name, semErrs.first)
			}
			continue
		}
		nodeResults, evalErr := interp.Eval([]ast.Node{node})
		if evalErr != nil {
			evalErr = explainEvalError(evalErr, block.Source(), node, interp, evalEnv)
			results = append(results, nil)
			hadErrors = true
			if firstErr == nil {
				firstErr = evalErr
			}

			// Create diagnostic based on error type
			diag := document.Diagnostic{
				Message: evalErr.Error(),
			}
			if cascErr, ok := errors.AsType[*interpreter.CascadingError](evalErr); ok {
				diag.Code = diagCodeCascadingError
				diag.Severity = "hint"
				diag.Detailed = cascErr.VarName
			} else {
				diag.Code = "eval_error"
				diag.Severity = "error"
			}
			applyEvalErrorRange(&diag, node, evalErr, lineOff)
			// Not errors.As: a line blocked by the failed one wraps its error.
			if caseFix, ok := evalErr.(*currencyCaseFix); ok {
				diag = caseFix.diagnostic("error", node, lineOff)
			}
			block.AddDiagnostic(diag)

			// Mark assigned variable as errored in the cloned env
			if assign, ok := node.(*ast.Assignment); ok {
				evalEnv.SetError(assign.Name, evalErr)
			}
			continue
		}
		attachNotes(block, interp.TakeNotes(), node, lineOff)
		hintCurrencyCase(block, node, interp, evalEnv, lineOff)
		if len(nodeResults) > 0 {
			results = append(results, nodeResults[0])
		} else {
			results = append(results, nil) // placeholder for zero-result statements (e.g., directives)
		}
	}

	// 4. Store results (may contain nil entries for failed statements)
	block.SetResults(results)

	// SetLastValue with the last non-nil result
	for _, result := range slices.Backward(results) {
		if result != nil {
			block.SetLastValue(result)
			break
		}
	}

	// 5. Only update env for variables where this block is the last definition.
	// Propagate errors back to the shared environment so downstream blocks see them.
	for _, varName := range block.Variables() {
		if lastDefBlock[varName] == blockID {
			if evalErrForVar, hasErr := evalEnv.GetError(varName); hasErr {
				// Variable errored in this block — propagate error to shared env
				env.SetError(varName, evalErrForVar)
			} else if val, ok := evalEnv.Get(varName); ok {
				env.Set(varName, val)
				// Clear any previous error for this variable (it succeeded now)
				env.ClearError(varName)
			}
		}
	}

	if hadErrors {
		// The semantic error, when there is one, names the block: it is
		// what the user must fix first and what the block reported before
		// clean statements were allowed to run alongside it.
		blockErr := firstNonNil(parseErr, semErrs.first, firstErr)
		if blockErr != nil {
			block.SetError(blockErr)
		}
		return blockErr
	}

	block.SetDirty(false)
	return nil
}

// semanticErrors is what the checker rejected in one block: the first
// error (which names the block) and the statement lines it applies to.
type semanticErrors struct {
	first error
	lines map[int]bool // block-relative 1-based lines with an error diagnostic
	// unattributable is set when some error carried no range, so no
	// statement can be proven clean; every statement is then skipped,
	// which is the pre-#113 behavior.
	unattributable bool
}

// skips reports whether node must not be interpreted because the
// checker rejected it (go-calcmark#113). Statements without a range
// cannot be proven clean and are skipped too.
func (se semanticErrors) skips(node ast.Node) bool {
	if se.first == nil {
		return false
	}
	if se.unattributable {
		return true
	}
	r := node.GetRange()
	if r == nil || r.Start.Line == 0 {
		return true
	}
	for line := r.Start.Line; line <= r.End.Line; line++ {
		if se.lines[line] {
			return true
		}
	}
	return false
}

// recordSemanticErrors attaches every error-severity checker diagnostic
// to the block and returns the set of statements they invalidate.
// Shared by both evaluation paths so they cannot drift.
func recordSemanticErrors(block *document.CalcBlock, diagnostics []semantic.Diagnostic, lineOff int) semanticErrors {
	se := semanticErrors{lines: make(map[int]bool)}
	for _, diag := range diagnostics {
		if surfacedHintCodes[diag.Code] {
			block.AddDiagnostic(blockHint(diag, lineOff))
			continue
		}
		if diag.Severity != semantic.Error {
			continue
		}
		blockDiag := document.Diagnostic{
			Severity: "error",
			Code:     diag.Code,
			Message:  diag.Message,
			Detailed: diag.Detailed,
		}
		if diag.Range != nil {
			blockDiag.Line = diag.Range.Start.Line
			blockDiag.Column = diag.Range.Start.Column
			blockDiag.DocLine = diag.Range.Start.Line + lineOff
			blockDiag.EndLine = diag.Range.End.Line + lineOff
			blockDiag.EndColumn = diag.Range.End.Column
			for line := diag.Range.Start.Line; line <= diag.Range.End.Line; line++ {
				se.lines[line] = true
			}
		} else {
			se.unattributable = true
		}
		block.AddDiagnostic(blockDiag)

		if se.first == nil {
			if blockDiag.DocLine > 0 {
				se.first = fmt.Errorf("line %d: %s: %s", blockDiag.DocLine, diag.Code, diag.Message)
			} else {
				se.first = fmt.Errorf("%s: %s", diag.Code, diag.Message)
			}
		}
	}
	return se
}

// surfacedHintCodes are the non-error semantic diagnostics a block carries
// to the editor. A hint never fails the block. Other non-error diagnostics
// (mixed data-size bases, unknown currency codes, literal division by zero)
// are not surfaced yet; each joins this list when it has been reviewed.
var surfacedHintCodes = map[string]bool{
	semantic.DiagPerNonTimeUnit: true,
}

// blockHint converts a semantic hint into a block diagnostic with
// document-absolute line numbers.
func blockHint(diag semantic.Diagnostic, lineOff int) document.Diagnostic {
	d := document.Diagnostic{
		Severity: strings.ToLower(diag.Severity.String()),
		Code:     diag.Code,
		Message:  diag.Message,
		Detailed: diag.Detailed,
	}
	if diag.Range != nil {
		d.Line = diag.Range.Start.Line
		d.Column = diag.Range.Start.Column
		d.DocLine = diag.Range.Start.Line + lineOff
		d.EndLine = diag.Range.End.Line + lineOff
		d.EndColumn = diag.Range.End.Column
	}
	return d
}

// hasErrorDiagnostic reports whether any diagnostic is error severity.
func hasErrorDiagnostic(diags []document.Diagnostic) bool {
	for _, d := range diags {
		if d.Severity == "error" {
			return true
		}
	}
	return false
}

// applyEvalErrorRange positions a runtime diagnostic. When the
// interpreter tagged the error with the failing expression's range
// (interpreter.PositionedError, go-calcmark#164) the diagnostic gets a
// full column span so editors can underline the exact token. Otherwise
// it falls back to the statement's start, as before.
//
// Line is block-relative; DocLine and EndLine are document-absolute,
// mirroring the semantic-checker diagnostics built above.
func applyEvalErrorRange(diag *document.Diagnostic, stmt ast.Node, err error, lineOff int) {
	if r := interpreter.PositionOf(err); r != nil && r.Start.Line > 0 {
		diag.Line = r.Start.Line
		diag.Column = r.Start.Column
		diag.DocLine = r.Start.Line + lineOff
		diag.EndLine = r.End.Line + lineOff
		diag.EndColumn = r.End.Column
		return
	}
	applyStatementRange(diag, stmt, lineOff)
}

// applyStatementRange anchors a diagnostic to the start of a whole
// statement. Guards against zero-valued ranges (some nodes use
// &ast.Range{}).
func applyStatementRange(diag *document.Diagnostic, stmt ast.Node, lineOff int) {
	r := stmt.GetRange()
	if r == nil || r.Start.Line == 0 {
		return
	}
	diag.Line = r.Start.Line
	diag.Column = r.Start.Column
	diag.DocLine = r.Start.Line + lineOff
}

// attachNotes records the interpreter's informational notes for one
// successfully evaluated statement as "info" diagnostics on the block,
// anchored to that statement. Shared by both evaluation paths so they
// cannot drift. Info diagnostics never count as errors anywhere
// (hasErrorDiagnostic keys on "error").
func attachNotes(block *document.CalcBlock, notes []interpreter.Note, stmt ast.Node, lineOff int) {
	for _, n := range notes {
		diag := document.Diagnostic{
			Severity: "info",
			Code:     n.Code,
			Message:  n.Message,
		}
		applyStatementRange(&diag, stmt, lineOff)
		block.AddDiagnostic(diag)
	}
}

// evaluateCalcBlock evaluates a single CalcBlock.
// Steps: parse → semantic check → interpret → store results
func (e *Evaluator) evaluateCalcBlock(blockID string, block *document.CalcBlock) error {
	return e.evaluateCalcBlockWithPass(context.Background(), blockID, block, nil, nil)
}

// evaluateCalcBlockWithPass evaluates a CalcBlock and optionally updates document frontmatter.
// If doc is non-nil, frontmatter assignments (@global, @exchange) update the document.
// Once ctx is done it stops before the next statement and returns ctx.Err().
func (e *Evaluator) evaluateCalcBlockWithPass(ctx context.Context, blockID string, block *document.CalcBlock, doc *document.Document, pass *evalPassState) error {
	// Clear previous errors and diagnostics
	block.SetError(nil)
	block.ClearDiagnostics()

	// Compute line offset for document-absolute line numbers in diagnostics
	var lineOff int
	if doc != nil {
		lineOff = pass.lineOffset(doc, blockID)
	}

	// 1. Parse source to AST
	source := strings.Join(block.Source(), "\n")
	if !strings.HasSuffix(source, "\n") {
		source += "\n"
	}

	// Parse with per-line recovery: a line that does not parse (say
	// `100 /` while the user is still typing) gets a parse_error and no
	// value, and every other statement in the block still evaluates.
	stmts, err := parser.ParseStatements(source)
	if err != nil {
		// Only whole-source failures (security limits) land here.
		block.SetError(err)
		return err
	}
	nodes := parsedNodes(stmts)
	parseErr := recordParseErrors(block, stmts, lineOff)

	// Store parsed AST, one entry per statement (nil where a line did
	// not parse) so it stays index-aligned with Results().
	block.SetStatements(statementNodes(stmts))

	// 2. Semantic check with current environment
	checker := semantic.NewChecker()

	// The checker sees the interpreter's environment,
	// but EXCLUDES variables that were PREVIOUSLY successfully evaluated in THIS block
	// to avoid false redefinition errors during incremental re-evaluation.
	// Note: Variables() may be populated by dependency analysis before evaluation,
	// so we check if the block has Results to determine if it's been evaluated before.
	hasBeenEvaluated := len(block.Results()) > 0 && !block.IsDirty()
	var previouslyDefinedSet map[string]struct{}
	if hasBeenEvaluated {
		previouslyDefinedSet = stringSet(block.Variables())
	}

	checker.GetEnvironment().SetOuter(definedBefore{env: e.env, except: previouslyDefinedSet})

	// Provide frontmatter context for @directive validation
	if doc != nil {
		checker.SetFrontmatter(doc.GetFrontmatter())
		checker.SetLineOffset(lineOff)
	}

	diagnostics := checker.Check(nodes)
	if doc != nil {
		explainDefinedBelowWithCache(diagnostics, doc, lineOff, pass.firstDefsPtr())
	}

	// Collect ALL semantic errors (not just the first).
	semErrs := recordSemanticErrors(block, diagnostics, lineOff)
	if semErrs.first != nil {
		block.SetError(semErrs.first)
	}

	// 3. Interpret statements with shared environment
	// Evaluate statements one by one to collect partial results even if a later statement fails.
	// Failed statements get nil placeholders to maintain 1:1 alignment with nodes.
	interp := interpreter.NewInterpreterWithEnv(e.env)
	// Translate the parser's block-relative AST line numbers to
	// doc-absolute 0-indexed lines so `definedLines` recorded in the
	// environment compares directly against the LSP's cursor position.
	interp.SetLineOffset(lineOff)
	if doc != nil {
		configureFromFrontmatter(interp, doc.GetFrontmatter())
	}
	results := make([]types.Type, 0, len(stmts))
	var firstErr error
	hadErrors := parseErr != nil

	for _, stmt := range stmts {
		// Lines that did not parse keep their slot with no value.
		if stmt.Err != nil {
			results = append(results, nil)
			explainUnitOnName(block, stmt.Err.Line, e.env)
			explainGlobalAssignment(block, stmt.Err.Line, doc)
			continue
		}
		node := stmt.Node
		// See the block-with-env path: checker-rejected statements are
		// skipped and their variable marked errored (go-calcmark#113).
		if semErrs.skips(node) {
			results = append(results, nil)
			hadErrors = true
			if assign, ok := node.(*ast.Assignment); ok {
				e.env.SetError(assign.Name, semErrs.first)
			}
			continue
		}
		nodeResults, err := interp.EvalContext(ctx, []ast.Node{node})
		if isCanceled(err) {
			block.SetError(err)
			return err
		}
		if err != nil {
			err = explainEvalError(err, block.Source(), node, interp, e.env)
			// Append nil placeholder to maintain 1:1 alignment with nodes
			results = append(results, nil)
			hadErrors = true

			// Track first error for legacy block.SetError() compatibility
			if firstErr == nil {
				firstErr = err
			}

			// Create diagnostic based on error type
			diag := document.Diagnostic{
				Message: err.Error(),
			}
			if cascErr, ok := errors.AsType[*interpreter.CascadingError](err); ok {
				diag.Code = diagCodeCascadingError
				diag.Severity = "hint"
				diag.Detailed = cascErr.VarName
			} else {
				diag.Code = "eval_error"
				diag.Severity = "error"
			}

			applyEvalErrorRange(&diag, node, err, lineOff)
			// Not errors.As: a line blocked by the failed one wraps its error.
			if caseFix, ok := err.(*currencyCaseFix); ok {
				diag = caseFix.diagnostic("error", node, lineOff)
			}
			block.AddDiagnostic(diag)

			// If the statement is an assignment, mark the variable as errored
			if assign, ok := node.(*ast.Assignment); ok {
				e.env.SetError(assign.Name, err)
			}

			continue
		}
		attachNotes(block, interp.TakeNotes(), node, lineOff)
		hintCurrencyCase(block, node, interp, e.env, lineOff)
		if len(nodeResults) > 0 {
			results = append(results, nodeResults[0])
		} else {
			results = append(results, nil) // placeholder for zero-result statements (e.g., directives)
		}
	}

	// Store results (may contain nil entries for failed statements)
	block.SetResults(results)

	// SetLastValue with the last non-nil result
	for _, result := range slices.Backward(results) {
		if result != nil {
			block.SetLastValue(result)
			break
		}
	}

	// If there were errors, set legacy error and return first error
	if hadErrors {
		// The semantic error, when there is one, names the block (see
		// the block-with-env path).
		blockErr := firstNonNil(parseErr, semErrs.first, firstErr)
		if blockErr != nil {
			block.SetError(blockErr)
		}
		return blockErr
	}

	// Mark as clean (evaluated successfully — all statements passed)
	block.SetDirty(false)

	return nil
}

// definedBefore shows the semantic checker the names defined so far. It reads
// the interpreter's environment in place: copying it for every block made
// evaluation slower with the square of the document's length.
//
// A name whose calculation failed counts as defined, with no value, so using it
// is reported as blocked by that failure and not as an undefined variable.
type definedBefore struct {
	env    *interpreter.Environment
	except map[string]struct{} // names this block defined last time
}

func (d definedBefore) Lookup(name string) (types.Type, bool) {
	if _, skip := d.except[name]; skip {
		return nil, false
	}
	if value, ok := d.env.Get(name); ok {
		return value, true
	}
	_, failed := d.env.GetError(name)
	return nil, failed
}

func (d definedBefore) All() map[string]types.Type {
	all := d.env.GetAllVariables()
	for name := range d.env.GetAllErroredVars() {
		if _, ok := all[name]; !ok {
			all[name] = nil
		}
	}
	for name := range d.except {
		delete(all, name)
	}
	return all
}

// evalPassState holds per-pass caches computed once per document evaluation
// so per-block helpers stay O(1) instead of rescanning the document.
type evalPassState struct {
	lineOffsets map[string]int
	firstDefs   map[string]int
}

func newEvalPassState(doc *document.Document) *evalPassState {
	if doc == nil {
		return nil
	}
	return &evalPassState{
		lineOffsets: blockLineOffsets(doc),
	}
}

func (p *evalPassState) lineOffset(doc *document.Document, blockID string) int {
	if p != nil {
		if off, ok := p.lineOffsets[blockID]; ok {
			return off
		}
	}
	return blockLineOffset(doc, blockID)
}

func (p *evalPassState) firstDefsPtr() *map[string]int {
	if p == nil {
		return nil
	}
	return &p.firstDefs
}

func stringSet(items []string) map[string]struct{} {
	if len(items) == 0 {
		return nil
	}
	set := make(map[string]struct{}, len(items))
	for _, s := range items {
		set[s] = struct{}{}
	}
	return set
}

// blockLineOffsets computes document-absolute line offsets for all blocks in a
// single O(B) pass, avoiding O(B^2) repeated prefix walks.
func blockLineOffsets(doc *document.Document) map[string]int {
	blocks := doc.GetBlocks()
	offsets := make(map[string]int, len(blocks))
	offset := 0
	if fm := doc.GetFrontmatter(); fm != nil {
		offset = fm.LineCount()
	}
	for _, node := range blocks {
		if node.HostLineOffset > 0 {
			offsets[node.ID] = node.HostLineOffset
		} else {
			offsets[node.ID] = offset
		}
		offset += len(node.Block.Source())
	}
	return offsets
}

// blockLineOffset computes the document-absolute line offset for a block.
// This counts frontmatter lines + all source lines of preceding blocks so that
// the semantic checker can produce document-absolute line numbers in diagnostics.
//
// Explicit-segmentation parsers (notably impl/embedded.BuildDocument for
// fenced sources) set BlockNode.HostLineOffset per-block so fence delimiter
// lines that aren't represented in any block's Source() get accounted for
// correctly. Prefer it when nonzero; otherwise fall back to the flat-CM
// contiguous-block-source arithmetic, which is correct for sources where
// every host-doc line lives inside some block's Source().
// BlockLineOffset is the number of document lines before block
// targetID's first line, frontmatter included.
func BlockLineOffset(doc *document.Document, targetID string) int {
	return blockLineOffset(doc, targetID)
}

func blockLineOffset(doc *document.Document, targetID string) int {
	if node, ok := doc.GetBlock(targetID); ok && node.HostLineOffset > 0 {
		return node.HostLineOffset
	}

	offset := 0

	// Count frontmatter lines (including both --- delimiters)
	if fm := doc.GetFrontmatter(); fm != nil {
		offset = fm.LineCount()
	}

	// Count source lines of all blocks preceding the target
	for _, node := range doc.GetBlocks() {
		if node.ID == targetID {
			break
		}
		offset += len(node.Block.Source())
	}

	return offset
}

// configureFromFrontmatter wires the document's frontmatter (globals,
// exchange rates, measurement, fiscal year) into interp. A nil fm leaves
// interp as it is.
func configureFromFrontmatter(interp *interpreter.Interpreter, fm *document.Frontmatter) {
	if fm == nil {
		return
	}
	interp.SetDirectiveResolver(NewDirectiveResolver(fm))
	// Wire measurement conventions (pre-interpreter: affects unit name resolution)
	if fm.Measurement != nil {
		interp.SetMeasurement(&fm.Measurement.MeasurementConfig)
	}
	// Wire fiscal year configuration for FQ/FY expressions, including
	// the optional calendar_year_offset (defaults to "before").
	if fm.FiscalYearStarts != nil {
		interp.SetFiscalCalendar(
			fm.FiscalYearStarts.Month,
			fm.FiscalYearStarts.Day,
			toFYLabelMode(fm.CalendarYearOffset),
		)
	}
}

// EvalExpression evaluates one expression against the variables the
// last Evaluate defined, with doc's frontmatter. Editors use it to
// preview a rewrite of a line. Assignments are refused, so the
// variables never change and need no copy.
func (e *Evaluator) EvalExpression(doc *document.Document, expr string) (types.Type, error) {
	nodes, err := parser.Parse(strings.TrimSpace(expr) + "\n")
	if err != nil {
		return nil, err
	}
	for _, n := range nodes {
		if _, ok := n.(*ast.Assignment); ok {
			return nil, errors.New("EvalExpression takes an expression, not an assignment")
		}
	}
	interp := interpreter.NewInterpreterWithEnv(e.env)
	if doc != nil {
		configureFromFrontmatter(interp, doc.GetFrontmatter())
	}
	results, err := interp.Eval(nodes)
	if err != nil {
		return nil, err
	}
	if len(results) == 0 {
		return nil, nil
	}
	return results[len(results)-1], nil
}

// applyTransforms applies scale/convert_to frontmatter transforms to block results.
// If onlyIDs is nil, all blocks are transformed (used after full evaluation).
// If onlyIDs is non-nil, only those blocks are transformed (used by
// EvaluateAffectedBlocks to avoid double-transforming unaffected blocks).
// The interpreter environment is NOT affected — variable values stay raw.
// It reports false when a transform made a result too long to keep.
func applyTransforms(doc *document.Document, onlyIDs []string, lineOffsets map[string]int) bool {
	fm := doc.GetFrontmatter()
	if fm == nil || (fm.Scale == nil && fm.ConvertTo == nil) {
		return true
	}

	var idSet map[string]bool
	if len(onlyIDs) > 0 {
		idSet = make(map[string]bool, len(onlyIDs))
		for _, id := range onlyIDs {
			idSet[id] = true
		}
	}

	ok := true
	for _, node := range doc.GetBlocks() {
		if idSet != nil && !idSet[node.ID] {
			continue
		}
		if !applyBlockTransform(node, fm, lineOffsets[node.ID]) {
			ok = false
		}
	}
	return ok
}

// applyBlockTransform applies scale/convert_to to a single block's results.
// Statements that explicitly reference @scale are exempt from scaling
// to prevent double-scaling (e.g., "per_loaf = cost / @scale").
// It reports false when a result came out with too many digits, which is an
// error on that statement's line.
func applyBlockTransform(node *document.BlockNode, fm *document.Frontmatter, lineOff int) bool {
	// Blocks with errors still transform: their clean statements carry
	// values that must match the rest of the document (an errored line
	// is a nil result, which transform.Apply passes through).
	cb, ok := node.Block.(*document.CalcBlock)
	if !ok {
		return true
	}

	results := cb.Results()
	if len(results) == 0 {
		return true
	}

	statements := cb.Statements()

	// Compute per-statement scale exemption (cached for TUI reuse).
	exempt := make([]bool, len(results))
	for i := range results {
		if i < len(statements) {
			exempt[i] = ast.ContainsScaleRef(statements[i])
		}
	}
	cb.SetScaleExempt(exempt)

	// Snapshot pre-transform units for conversion detection.
	preUnits := make([]string, len(results))
	for i, r := range results {
		preUnits[i] = unitOf(r)
	}

	// Apply transforms per-result, skipping @scale-referencing statements.
	fits := true
	transformed := make([]types.Type, len(results))
	for i, r := range results {
		scale := fm.Scale
		if exempt[i] {
			// Statement uses @scale explicitly — exempt from scale transform.
			// Still apply convert_to (unit conversion is independent of scaling).
			scale = nil
		}
		result, err := interpreter.LimitDigits(transform.Apply(r, scale, fm.ConvertTo))
		if err != nil {
			fits = false
			cb.SetError(err)
			diag := document.Diagnostic{Severity: "error", Code: "eval_error", Message: err.Error()}
			if i < len(statements) {
				applyStatementRange(&diag, statements[i], lineOff)
			}
			cb.AddDiagnostic(diag)
			continue
		}
		transformed[i] = result
	}

	// Detect which results had their unit changed by convert_to.
	convertApplied := make([]bool, len(results))
	for i, t := range transformed {
		postUnit := unitOf(t)
		if preUnits[i] != "" && postUnit != "" && preUnits[i] != postUnit {
			convertApplied[i] = true
		}
	}
	cb.SetConvertApplied(convertApplied)

	cb.SetResults(transformed)

	for _, t := range slices.Backward(transformed) {
		if t != nil {
			cb.SetLastValue(t)
			break
		}
	}
	return fits
}

// unitOf returns the unit string for a result, or "" for non-unit types.
func unitOf(v types.Type) string {
	switch t := v.(type) {
	case *types.Quantity:
		return t.Unit
	case *types.Rate:
		if t.Amount != nil {
			return t.Amount.Unit
		}
	case *types.Fraction:
		return t.Unit
	}
	return ""
}
