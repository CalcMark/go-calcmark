package document

import (
	"fmt"
	"slices"
	"strings"

	"github.com/CalcMark/go-calcmark/v2/spec/ast"
	"github.com/CalcMark/go-calcmark/v2/spec/parser"
)

// DependencyAnalyzer extracts variable dependencies from CalcBlocks.
type DependencyAnalyzer struct{}

// NewDependencyAnalyzer creates a new dependency analyzer.
func NewDependencyAnalyzer() *DependencyAnalyzer {
	return &DependencyAnalyzer{}
}

// AnalyzeBlock parses a CalcBlock and extracts:
// - Variables defined (from assignments)
// - Variables referenced (from expressions)
func (da *DependencyAnalyzer) AnalyzeBlock(block *CalcBlock) error {
	if block == nil {
		return fmt.Errorf("nil block")
	}

	// Join source lines for parsing
	source := strings.Join(block.source, "\n") + "\n"

	// Parse with per-line recovery so a line that does not parse yet
	// (`100 /` mid-typing) still leaves the block's other definitions
	// and references visible to the rest of the document.
	stmts, err := parser.ParseStatements(source)
	if err != nil {
		block.SetError(err)
		return err
	}
	var parseErr error
	nodes := make([]ast.Node, 0, len(stmts))
	aligned := make([]ast.Node, len(stmts)) // nil where a line did not parse
	for i, s := range stmts {
		if s.Err != nil {
			if parseErr == nil {
				parseErr = s.Err
			}
			continue
		}
		nodes = append(nodes, s.Node)
		aligned[i] = s.Node
	}

	// Store parsed statements
	block.SetStatements(aligned)

	// Extract defined and referenced variables.
	// Use a map to track defined variables (deduplicates reassignments).
	definedSet := make(map[string]bool)
	definedOrder := []string{} // Preserve first-definition order
	referenced := make(map[string]bool)
	unitNames := make(map[string]bool)

	for _, node := range nodes {
		// Find variable definitions (assignments)
		if assignment, ok := node.(*ast.Assignment); ok {
			if !definedSet[assignment.Name] {
				definedSet[assignment.Name] = true
				definedOrder = append(definedOrder, assignment.Name)
			}
		}

		// Find variable references (identifiers)
		extractIdentifiers(node, referenced)
		extractUnitNames(node, unitNames)
	}

	// Remove self-references (variables defined in this block)
	dependencies := []string{}
	for varName := range referenced {
		if !definedSet[varName] {
			dependencies = append(dependencies, varName)
		}
	}

	block.SetVariables(definedOrder)
	block.SetDependencies(dependencies)
	block.SetUnitNameRefs(sortedKeys(unitNames))

	if parseErr != nil {
		block.SetError(parseErr)
		return parseErr
	}
	return nil
}

// ExtractStatementReferences returns the sorted set of variable names
// referenced by a single AST statement. For assignments, only RHS
// references are included (the defined variable is excluded by
// extractIdentifiers). Returns nil for a nil node.
// O(n) time where n is the number of AST nodes in the statement.
func ExtractStatementReferences(node ast.Node) []string {
	if node == nil {
		return nil
	}
	refs := make(map[string]bool)
	extractIdentifiers(node, refs)
	if len(refs) == 0 {
		return nil
	}
	result := make([]string, 0, len(refs))
	for name := range refs {
		result = append(result, name)
	}
	slices.Sort(result)
	return result
}

// extractIdentifiers recursively finds all identifier references in an AST.
func extractIdentifiers(node ast.Node, identifiers map[string]bool) {
	walkExpr(node, func(n ast.Node) {
		if id, ok := n.(*ast.Identifier); ok {
			identifiers[id.Name] = true
		}
	})
}

// walkExpr calls visit on node and every expression node beneath it, in
// pre-order. An assignment's target name is not a node, so it is never
// visited. O(n) in the number of AST nodes.
func walkExpr(node ast.Node, visit func(ast.Node)) {
	if node == nil {
		return
	}
	visit(node)

	switch n := node.(type) {
	case *ast.Expression:
		walkExpr(n.Expr, visit)
	case *ast.Assignment:
		walkExpr(n.Value, visit)
	case *ast.BinaryOp:
		walkExpr(n.Left, visit)
		walkExpr(n.Right, visit)
	case *ast.UnaryOp:
		walkExpr(n.Operand, visit)
	case *ast.ComparisonOp:
		walkExpr(n.Left, visit)
		walkExpr(n.Right, visit)
	case *ast.FunctionCall:
		for _, arg := range n.Arguments {
			walkExpr(arg, visit)
		}
	case *ast.UnitConversion:
		// TargetUnit is a string, not a node.
		walkExpr(n.Quantity, visit)
	case *ast.NapkinConversion:
		walkExpr(n.Expression, visit)
	case *ast.PercentageOf:
		walkExpr(n.Percentage, visit)
		walkExpr(n.Value, visit)
	case *ast.PercentOff:
		walkExpr(n.Percentage, visit)
		walkExpr(n.Base, visit)
	case *ast.AsPercentOf:
		walkExpr(n.Numerator, visit)
		walkExpr(n.Denominator, visit)
	case *ast.RateLiteral:
		walkExpr(n.Amount, visit)
	}
	// Other literals have no child expressions.
}

// extractUnitNames collects the unit symbols the interpreter reads as a
// variable when one has that name: the denominator of a slash rate
// ("20 / s") and the unit of a number literal ("3x"). "per" rates are
// explicit rate wording and never read a variable.
func extractUnitNames(node ast.Node, names map[string]bool) {
	walkExpr(node, func(n ast.Node) {
		switch v := n.(type) {
		case *ast.RateLiteral:
			if !v.ViaPer {
				names[v.PerUnit] = true
			}
		case *ast.QuantityLiteral:
			if v.Expr == nil {
				names[v.Unit] = true
			}
		case *ast.DurationLiteral:
			if word := v.UnitWord(); word != "" {
				names[word] = true
			}
		}
	})
}

// sortedKeys returns a set's members in sorted order.
func sortedKeys(set map[string]bool) []string {
	keys := make([]string, 0, len(set))
	for k := range set {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}
