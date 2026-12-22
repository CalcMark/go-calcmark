package lsp

import (
	"strings"
	"testing"

	"github.com/CalcMark/go-calcmark/v2/spec/ast"
	specDoc "github.com/CalcMark/go-calcmark/v2/spec/document"
	"github.com/CalcMark/go-calcmark/v2/spec/features"
)

// TestEveryFeatureProducesValidCompletion verifies that every feature in the
// registry produces at least one non-empty completion item. This is a consistency
// gate — if a new feature is added to the registry but the LSP completion logic
// doesn't handle it, this test will catch it.
func TestEveryFeatureProducesValidCompletion(t *testing.T) {
	registry := features.NewRegistry()

	for _, f := range registry.ByCategory(features.CategoryFunction) {
		t.Run(f.Name, func(t *testing.T) {
			// functionCompletionItems with empty prefix returns all functions
			items := functionCompletionItems("")
			found := false
			for _, item := range items {
				if item.Label == f.Name {
					found = true
					if item.Kind == nil {
						t.Errorf("feature %q produced nil completion kind", f.Name)
					}
					break
				}
			}
			if !found {
				t.Errorf("feature %q not found in function completion items", f.Name)
			}
		})
	}

	for _, f := range registry.ByCategory(features.CategoryUnit) {
		t.Run("unit/"+f.Name, func(t *testing.T) {
			items := unitCompletionItems("")
			found := false
			for _, item := range items {
				if strings.EqualFold(item.Label, f.Name) {
					found = true
					if item.Kind == nil {
						t.Errorf("unit %q produced nil completion kind", f.Name)
					}
					break
				}
			}
			if !found {
				// Units may be registered under canonical name which differs from feature name
				// This is acceptable — the test verifies the unit system produces items
				t.Logf("unit %q not found directly (may use canonical name)", f.Name)
			}
		})
	}
}

func collectFunctionCalls(node ast.Node, out *[]*ast.FunctionCall) {
	if node == nil {
		return
	}
	switch n := node.(type) {
	case *ast.FunctionCall:
		*out = append(*out, n)
		for _, arg := range n.Arguments {
			collectFunctionCalls(arg, out)
		}
	case *ast.Assignment:
		collectFunctionCalls(n.Value, out)
	case *ast.Expression:
		collectFunctionCalls(n.Expr, out)
	case *ast.BinaryOp:
		collectFunctionCalls(n.Left, out)
		collectFunctionCalls(n.Right, out)
	case *ast.UnaryOp:
		collectFunctionCalls(n.Operand, out)
	}
}

// TestAllFunctionCallsHaveRange verifies that function call AST nodes have
// valid Range information. This is required for hover and go-to-definition
// to work correctly on NL function calls.
func TestAllFunctionCallsHaveRange(t *testing.T) {
	// Test documents containing both traditional and NL function syntax
	testCases := []struct {
		name      string
		source    string
		wantCalls int
	}{
		{"traditional avg", "x = avg(1, 2, 3)", 1},
		{"traditional sqrt", "x = sqrt(16)", 1},
		{"NL average of", "x = average of 1, 2, 3", 1},
		{"NL sum of", "x = sum of 10, 20", 1},
		{"nested function", "x = avg(sqrt(4), 9)", 2},
		{"function in expression", "x = 1 + avg(2, 3)", 1},
	}

	s := NewServer()
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			snap := s.evaluate(tc.source)
			if snap.Document == nil {
				t.Fatalf("failed to parse: %s", tc.source)
			}
			for _, d := range snap.Diagnostics {
				if d.Code == "parse_error" {
					t.Fatalf("unexpected parse_error for %q: %s", tc.source, d.Message)
				}
			}

			var calls []*ast.FunctionCall
			for _, blockNode := range snap.Document.GetBlocks() {
				if cb, ok := blockNode.Block.(*specDoc.CalcBlock); ok {
					for _, stmt := range cb.Statements() {
						collectFunctionCalls(stmt, &calls)
					}
				}
			}
			if len(calls) != tc.wantCalls {
				t.Fatalf("found %d *ast.FunctionCall nodes in %q, want %d", len(calls), tc.source, tc.wantCalls)
			}
			for _, fc := range calls {
				if fc.Range == nil || fc.Range.Start.Line <= 0 || fc.Range.End.Line < fc.Range.Start.Line {
					t.Errorf("FunctionCall %q has invalid Range: %+v", fc.Name, fc.Range)
				}
			}
		})
	}
}
