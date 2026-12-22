package parser

import (
	"reflect"
	"testing"

	"github.com/CalcMark/go-calcmark/v2/spec/ast"
)

// refsIn parses src and returns its directive references with the parts
// that say how and where they were written set aside.
func refsIn(t *testing.T, src string) (ast.Node, *ast.DirectiveRef) {
	t.Helper()
	nodes, err := Parse(src + "\n")
	if err != nil {
		t.Fatalf("Parse(%q): %v", src, err)
	}
	expr := nodes[0]
	if a, ok := expr.(*ast.Assignment); ok {
		expr = a.Value
	}
	if q, ok := expr.(*ast.QuantityLiteral); ok {
		expr = q.Expr
	}
	ref, ok := expr.(*ast.DirectiveRef)
	if !ok {
		t.Fatalf("Parse(%q) holds %T, want a directive reference", src, expr)
	}
	return nodes[0], ref
}

// `@name` is the same reference as `@globals.name` (go-calcmark#250 S1).
func TestShorthandIsTheSameReference(t *testing.T) {
	tests := []struct{ short, long string }{
		{"x = @tax_rate", "x = @globals.tax_rate"},
		{"x = @rate kg", "x = @globals.rate kg"},
		{"x = @exchange", "x = @globals.exchange"},
		{"x = @größe", "x = @globals.größe"},
	}
	for _, tt := range tests {
		t.Run(tt.short, func(t *testing.T) {
			_, short := refsIn(t, tt.short)
			_, long := refsIn(t, tt.long)
			if short.Directive != long.Directive || short.Field != long.Field {
				t.Errorf("%q reads as @%s.%s, want @%s.%s", tt.short, short.Directive, short.Field, long.Directive, long.Field)
			}
		})
	}
}

// Messages quote a reference as it was typed, and an editor replaces
// exactly that text, so a reference knows its spelling and its place.
func TestReferenceKnowsItsSpellingAndPlace(t *testing.T) {
	tests := []struct {
		src, written string
		start, end   int // 1-indexed columns, end exclusive
	}{
		{"x = @tax_rate", "@tax_rate", 5, 14},
		{"x = @globals.tax_rate", "@globals.tax_rate", 5, 22},
		{"x = @scale", "@scale", 5, 11},
		{"@rate kg", "@rate", 1, 6},
	}
	for _, tt := range tests {
		t.Run(tt.src, func(t *testing.T) {
			_, ref := refsIn(t, tt.src)
			if got := ref.Written(); got != tt.written {
				t.Errorf("Written() = %q, want %q", got, tt.written)
			}
			want := &ast.Range{
				Start: ast.Position{Line: 1, Column: tt.start},
				End:   ast.Position{Line: 1, Column: tt.end},
			}
			if !reflect.DeepEqual(ref.Range, want) {
				t.Errorf("Range = %+v, want %+v", ref.Range, want)
			}
		})
	}
}
