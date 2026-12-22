package document

import (
	"fmt"
	"slices"

	"github.com/CalcMark/go-calcmark/v2/spec/types"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// EnvironmentWriter can receive frontmatter values during evaluation.
// This interface is implemented by impl/interpreter.Environment.
// It decouples the spec/document package from the impl/interpreter package.
type EnvironmentWriter interface {
	Set(name string, value types.Type)
	SetExchangeRate(from, to string, rate decimal.Decimal)
}

// Document represents a CalcMark document with incremental evaluation.
// Tracks blocks, dependencies, and provides efficient change propagation.
//
// Note: Document is a pure data structure and does NOT contain interpreter state.
// The impl/document.Evaluator is responsible for evaluation with its own environment.
type Document struct {
	blocks      []*BlockNode          // Ordered blocks
	blockIndex  map[string]*BlockNode // UUID -> Block for fast lookup
	varToBlocks map[string][]string   // Dependency graph: Variable -> Block UUIDs
	frontmatter *Frontmatter          // Parsed frontmatter (exchange rates, globals)
	fencesOnly  bool                  // Only cm fences calculate; every other line is text
}

// FencesOnly reports whether only cm fences calculate in this document, so
// no other line was ever meant to.
func (d *Document) FencesOnly() bool {
	return d.fencesOnly
}

// BlockNode wraps a Block with metadata for incremental updates.
type BlockNode struct {
	ID    string // UUID (session-ephemeral)
	Block Block  // Underlying block (CalcBlock or TextBlock)

	// HostLineOffset is the count of host-document lines that
	// precede this block's first source line. A diagnostic on the
	// block's source line N (1-based) maps to host-document line
	// HostLineOffset + N.
	//
	// Default 0 — flat-CM parsing (NewDocument) leaves it unset and
	// the evaluator falls back to its contiguous-block-source
	// arithmetic (impl/document.blockLineOffset). Explicit-segmentation
	// parsers like impl/embedded.BuildDocument set it per-block to
	// account for fence delimiter lines that aren't represented in
	// any block's Source(). If you set it, set it on every block
	// for clarity.
	HostLineOffset int
}

// NewDocument creates a new document from CalcMark source and eagerly parses it.
// A source whose frontmatter sets calcmark.mode: embedded reads only its
// closed cm fences as calc; any other source reads bare calc lines too.
func NewDocument(source string) (*Document, error) {
	return NewDocumentEditing(source, -1)
}

// NewDocumentEditing is NewDocument with the caret on editingLine, a
// 0-based line of source (frontmatter included; -1 for none). An
// unfinished assignment on that line stays in its calc block so an
// editor does not re-classify the line on every keystroke; see
// Detector.WithEditingLine.
func NewDocumentEditing(source string, editingLine int) (*Document, error) {
	return newDocument(source, editingLine, "")
}

// NewDocumentInMode is NewDocument with the mode set by the caller rather
// than read from calcmark.mode. A tool that knows the file type passes
// ModeEmbedded for a markdown file, which is embedded whatever its
// frontmatter says; an empty mode reads the key as NewDocument does.
func NewDocumentInMode(source string, mode Mode) (*Document, error) {
	return newDocument(source, -1, mode)
}

// NewDocumentEditingInMode is NewDocumentEditing with the mode set by the
// caller, as NewDocumentInMode; an empty mode reads calcmark.mode.
func NewDocumentEditingInMode(source string, editingLine int, mode Mode) (*Document, error) {
	return newDocument(source, editingLine, mode)
}

// newDocument parses source with the caret on editingLine (-1 for none),
// in mode, or in the mode its frontmatter declares when mode is empty.
func newDocument(source string, editingLine int, mode Mode) (*Document, error) {
	// Parse frontmatter first (if present)
	fm, remaining, err := ParseFrontmatter(source)
	if err != nil {
		return nil, fmt.Errorf("frontmatter: %w", err)
	}

	doc := &Document{
		blocks:      []*BlockNode{},
		blockIndex:  make(map[string]*BlockNode),
		varToBlocks: make(map[string][]string),
		frontmatter: fm,
	}

	// Detect blocks from remaining source (after frontmatter)
	detector := NewDetector()
	if mode == "" && fm != nil {
		mode = fm.Mode
	}
	if mode == ModeEmbedded {
		detector.WithFencesOnly()
		doc.fencesOnly = true
	}
	if fm != nil {
		detector.WithGlobals(fm.HasGlobal)
	}
	if editingLine >= 0 {
		// The detector sees the source after the frontmatter.
		detector.WithEditingLine(editingLine - fm.LineCount())
	}
	blocks, err := detector.DetectBlocks(remaining)
	if err != nil {
		return nil, err
	}

	// Wrap blocks with UUIDs
	for _, block := range blocks {
		node := &BlockNode{
			ID:    uuid.New().String(),
			Block: block,
		}
		doc.blocks = append(doc.blocks, node)
		doc.blockIndex[node.ID] = node
	}

	// Build dependency graph for calculation blocks
	doc.rebuildDependencies()

	// NOTE: We do NOT evaluate here because:
	// 1. The TUI needs to create documents with semantic errors so users can see/fix them
	// 2. Evaluation happens incrementally as blocks are edited
	// 3. Errors are stored in block diagnostics and displayed in the TUI
	//
	// For evaluation, use impl/document.Evaluator after creating the document.

	return doc, nil
}

// GetBlocks returns all blocks in order.
func (d *Document) GetBlocks() []*BlockNode {
	return d.blocks
}

// GetBlock returns a block by ID.
func (d *Document) GetBlock(id string) (*BlockNode, bool) {
	node, ok := d.blockIndex[id]
	return node, ok
}

// UpdateResult contains information about what changed in the document.
type UpdateResult struct {
	// ModifiedBlockID is the block that was directly modified
	ModifiedBlockID string

	// AffectedBlockIDs are all blocks that need UI updates
	// (includes modified block + dependents)
	AffectedBlockIDs []string

	// Diagnostics from semantic validation
	Diagnostics []Diagnostic
}

// Diagnostic represents a validation issue with source position info.
type Diagnostic struct {
	BlockID   string
	Severity  string // "error", "warning", "hint" (cascading/blocked), "info" (note on a successful result)
	Code      string
	Message   string
	Detailed  string // Detailed explanation with context and guidance (from semantic checker)
	Line      int    // 1-indexed line number within the block (for block-internal lookups)
	Column    int    // 1-indexed column number
	DocLine   int    // 1-indexed document-absolute line number (0 if unknown)
	EndLine   int    // 1-indexed end line (0 if unknown — falls back to start line)
	EndColumn int    // 1-indexed end column (0 if unknown — falls back to end-of-line)
	Data      any    // Structured payload for editors (LSP Diagnostic.data); nil for most diagnostics
}

// ReplaceBlockSource replaces the source of a block and propagates changes.
// Returns only the affected block IDs for efficient UI updates.
func (d *Document) ReplaceBlockSource(blockID string, newSource []string) (*UpdateResult, error) {
	node, ok := d.blockIndex[blockID]
	if !ok {
		return nil, fmt.Errorf("block not found: %s", blockID)
	}

	// Update source
	switch b := node.Block.(type) {
	case *CalcBlock:
		b.source = newSource
		b.SetDirty(true)
	case *TextBlock:
		b.source = newSource
		b.SetDirty(true)
	}

	// Rebuild dependencies for this block
	affectedIDs := []string{blockID}

	if calcBlock, ok := node.Block.(*CalcBlock); ok {
		// Get old variables this block defined
		oldVars := calcBlock.Variables()

		// Re-analyze dependencies (would need parser integration here)
		// For now, mark as dirty

		// Find blocks that depended on variables this block defined
		for _, varName := range oldVars {
			if depBlockIDs, exists := d.varToBlocks[varName]; exists {
				affectedIDs = append(affectedIDs, depBlockIDs...)
			}
		}
	}

	// Mark affected blocks as dirty
	for _, id := range affectedIDs {
		if affNode, ok := d.blockIndex[id]; ok {
			affNode.Block.SetDirty(true)
		}
	}

	// Remove duplicates
	affectedIDs = uniqueStrings(affectedIDs)

	return &UpdateResult{
		ModifiedBlockID:  blockID,
		AffectedBlockIDs: affectedIDs,
	}, nil
}

// InsertBlock inserts a new block after the specified block ID.
func (d *Document) InsertBlock(afterBlockID string, blockType BlockType, source []string) (*UpdateResult, error) {
	// Find position
	pos := -1
	for i, node := range d.blocks {
		if node.ID == afterBlockID {
			pos = i
			break
		}
	}

	if pos == -1 {
		return nil, fmt.Errorf("block not found: %s", afterBlockID)
	}

	// Create new block
	var block Block
	if blockType == BlockCalculation {
		block = NewCalcBlock(source)
	} else {
		block = NewTextBlock(source)
	}

	newNode := &BlockNode{
		ID:    uuid.New().String(),
		Block: block,
	}

	// Insert into blocks array
	d.blocks = append(d.blocks[:pos+1], append([]*BlockNode{newNode}, d.blocks[pos+1:]...)...)
	d.blockIndex[newNode.ID] = newNode

	// Rebuild dependencies (this analyzes the new block and updates varToBlocks)
	err := d.rebuildDependencies()
	if err != nil {
		return nil, err
	}

	// Collect affected blocks: the new block + all blocks that transitively depend
	// on variables defined by the new block
	affectedIDs := []string{newNode.ID}

	if calcBlock, ok := newNode.Block.(*CalcBlock); ok {
		// Use GetTransitiveDependents to find ALL affected blocks (direct + transitive)
		changedVars := calcBlock.Variables()
		transitiveIDs := d.GetTransitiveDependents(changedVars)
		affectedIDs = append(affectedIDs, transitiveIDs...)
	}

	// Remove duplicates
	affectedIDs = uniqueStrings(affectedIDs)

	return &UpdateResult{
		ModifiedBlockID:  newNode.ID,
		AffectedBlockIDs: affectedIDs,
	}, nil
}

// DeleteBlock removes a block and updates dependents.
func (d *Document) DeleteBlock(blockID string) (*UpdateResult, error) {
	// Find position
	pos := -1
	for i, node := range d.blocks {
		if node.ID == blockID {
			pos = i
			break
		}
	}

	if pos == -1 {
		return nil, fmt.Errorf("block not found: %s", blockID)
	}

	// Remove from array
	d.blocks = append(d.blocks[:pos], d.blocks[pos+1:]...)
	delete(d.blockIndex, blockID)

	// Rebuild dependencies
	err := d.rebuildDependencies()
	if err != nil {
		return nil, err
	}

	// All blocks after this position might be affected
	affectedIDs := []string{}
	for i := pos; i < len(d.blocks); i++ {
		if d.blocks[i].Block.Type() == BlockCalculation {
			affectedIDs = append(affectedIDs, d.blocks[i].ID)
		}
	}

	return &UpdateResult{
		ModifiedBlockID:  blockID,
		AffectedBlockIDs: affectedIDs,
	}, nil
}

// rebuildDependencies rebuilds the variable → blocks dependency graph.
// This is called after structural changes to the document.
func (d *Document) rebuildDependencies() error {
	// Clear existing mappings
	d.varToBlocks = make(map[string][]string)
	analyzer := NewDependencyAnalyzer()

	// For each calc block, analyze dependencies
	for _, node := range d.blocks {
		if calcBlock, ok := node.Block.(*CalcBlock); ok {
			// Analyze the block to extract defined/referenced variables
			err := analyzer.AnalyzeBlock(calcBlock)
			if err != nil {
				// Store error but continue analyzing other blocks
				calcBlock.SetError(err)
				continue
			}

			// Variables and dependencies are tracked in the second pass below
		}
	}

	// Second pass: build dependency graph
	// For each block, find which earlier blocks define its dependencies
	envVars := make(map[string]string) // var name → block ID that defines it

	for _, node := range d.blocks {
		if calcBlock, ok := node.Block.(*CalcBlock); ok {
			// For each dependency of this block
			for _, depVar := range calcBlock.Dependencies() {
				if _, exists := envVars[depVar]; exists {
					d.varToBlocks[depVar] = append(d.varToBlocks[depVar], node.ID)
				}
			}
			// A unit symbol naming an earlier variable reads that variable.
			for _, depVar := range calcBlock.UnitNameRefs() {
				if _, exists := envVars[depVar]; exists && !slices.Contains(calcBlock.Dependencies(), depVar) {
					d.varToBlocks[depVar] = append(d.varToBlocks[depVar], node.ID)
				}
			}

			// Update environment with variables this block defines
			for _, varName := range calcBlock.Variables() {
				envVars[varName] = node.ID
			}
		}
	}

	return nil
}

// uniqueStrings removes duplicates from a string slice.
func uniqueStrings(strs []string) []string {
	seen := make(map[string]bool)
	result := []string{}
	for _, s := range strs {
		if !seen[s] {
			seen[s] = true
			result = append(result, s)
		}
	}
	return result
}

// GetTransitiveDependents returns all block IDs that transitively depend on
// any of the given variables. This follows the dependency chain:
// if a→b→c, changing 'a' returns blocks containing 'b' AND 'c'.
//
// This is the key API for reactive UIs: when a variable changes, call this
// to get the minimal set of blocks that need re-evaluation.
func (d *Document) GetTransitiveDependents(changedVars []string) []string {
	affected := make(map[string]bool)
	visited := make(map[string]bool)

	// Start with all variables that changed
	varsToProcess := make([]string, len(changedVars))
	copy(varsToProcess, changedVars)

	for len(varsToProcess) > 0 {
		// Pop a variable
		varName := varsToProcess[0]
		varsToProcess = varsToProcess[1:]

		if visited[varName] {
			continue
		}
		visited[varName] = true

		// Find all blocks that depend on this variable
		for _, blockID := range d.varToBlocks[varName] {
			if affected[blockID] {
				continue
			}
			affected[blockID] = true

			// Find variables defined by this block - they're now "changed" too
			if node, ok := d.blockIndex[blockID]; ok {
				if cb, ok := node.Block.(*CalcBlock); ok {
					for _, definedVar := range cb.Variables() {
						if !visited[definedVar] {
							varsToProcess = append(varsToProcess, definedVar)
						}
					}
				}
			}
		}
	}

	// Convert to slice
	result := make([]string, 0, len(affected))
	for blockID := range affected {
		result = append(result, blockID)
	}
	return result
}

// GetBlocksInDependencyOrder returns block IDs sorted so that dependencies
// come before dependents. This is a topological sort based on the dependency graph.
// Useful for evaluating blocks in the correct order after a change.
func (d *Document) GetBlocksInDependencyOrder(blockIDs []string) []string {
	// Build a set for quick lookup
	blockSet := make(map[string]bool)
	for _, id := range blockIDs {
		blockSet[id] = true
	}

	// Return in document order (which is already topologically sorted for top-down semantics)
	// This works because CalcMark has top-down semantics: variables must be defined before use
	result := make([]string, 0, len(blockIDs))
	for _, node := range d.blocks {
		if blockSet[node.ID] {
			result = append(result, node.ID)
		}
	}
	return result
}

// GetFrontmatter returns the document's frontmatter (may be nil).
func (d *Document) GetFrontmatter() *Frontmatter {
	return d.frontmatter
}

// SetFrontmatter replaces the document's frontmatter.
func (d *Document) SetFrontmatter(fm *Frontmatter) {
	d.frontmatter = fm
}

// EnsureFrontmatter returns the frontmatter, creating an empty one if nil.
func (d *Document) EnsureFrontmatter() *Frontmatter {
	if d.frontmatter == nil {
		d.frontmatter = &Frontmatter{
			Exchange: make(map[string]decimal.Decimal),
			Globals:  make(map[string]string),
		}
	}
	return d.frontmatter
}

// ApplyFrontmatter injects frontmatter values (exchange rates, globals) into
// the given environment. This should be called before evaluation.
// The env parameter must implement EnvironmentWriter (e.g., *interpreter.Environment).
func (d *Document) ApplyFrontmatter(env EnvironmentWriter) error {
	if d.frontmatter == nil {
		return nil
	}

	// Apply exchange rates
	for key, rate := range d.frontmatter.Exchange {
		from, to, err := ParseExchangeRateKey(key)
		if err != nil {
			return fmt.Errorf("apply frontmatter: %w", err)
		}
		env.SetExchangeRate(from, to, rate)
	}

	// Globals are no longer injected as bare variables.
	// Use @globals.name syntax in expressions to reference them.

	return nil
}
