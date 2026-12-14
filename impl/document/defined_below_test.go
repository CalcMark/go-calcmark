package document

import (
	"strings"
	"testing"

	"github.com/CalcMark/go-calcmark/v2/spec/document"
)

// diagMessages evaluates source and returns every calc-block diagnostic
// message whose doc line is `line` (1-based).
func diagMessages(t *testing.T, source string, line int) []string {
	t.Helper()
	doc, err := document.NewDocument(source)
	if err != nil {
		t.Fatalf("NewDocument: %v", err)
	}
	_ = NewEvaluator().Evaluate(doc)
	var out []string
	for _, b := range doc.GetBlocks() {
		cb, ok := b.Block.(*document.CalcBlock)
		if !ok {
			continue
		}
		for _, d := range cb.Diagnostics() {
			if d.DocLine == line {
				out = append(out, d.Message)
			}
		}
	}
	return out
}

// A name used above its definition says where the definition is, since
// the fix is to reorder lines, not to retype the name (UI fix plan, A1).
func TestUndefinedVariable_DefinedBelowSaysWhere(t *testing.T) {
	cases := map[string]struct {
		source string
		want   []string
	}{
		"later block": {
			source: "total = rent + food\n\nNotes\n\nrent = 1200\nfood = 400\n",
			want: []string{
				`undefined variable "rent" — it is defined below, on line 5`,
				`undefined variable "food" — it is defined below, on line 6`,
			},
		},
		"same block": {
			source: "a = b + 1\nb = 2\n",
			want:   []string{`undefined variable "b" — it is defined below, on line 2`},
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			got := strings.Join(diagMessages(t, c.source, 1), " | ")
			for _, w := range c.want {
				if !strings.Contains(got, w) {
					t.Errorf("messages %q should contain %q", got, w)
				}
			}
		})
	}
}

func TestUndefinedVariable_NotDefinedAnywhereHasNoHint(t *testing.T) {
	for _, m := range diagMessages(t, "total = rent + 1\n", 1) {
		if strings.Contains(m, "below") {
			t.Errorf("unexpected hint: %q", m)
		}
	}
}

// "first defined at line N" names the line of the first definition.
// It read "line 7" for a first definition on line 1, and "line 9" for
// one on line 3 (UI assessment 2026-12-13).
func TestReassignment_NamesTheFirstDefinitionLine(t *testing.T) {
	cases := map[string]struct {
		source  string
		useLine int
		want    string
	}{
		"same block": {
			source:  "price = 10\nprice = 12\n",
			useLine: 2,
			want:    "first defined at line 1)",
		},
		"earlier block": {
			source:  "rent = 1200\nfood = 400\ntotal = rent + food\n\nMore notes\n\ntotal = rent + food\n",
			useLine: 7,
			want:    "first defined at line 3)",
		},
		"after frontmatter": {
			source:  "---\nscale: 2\n---\n\nprice = 10\n\nNotes\n\nprice = 12\n",
			useLine: 9,
			want:    "first defined at line 5)",
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			got := strings.Join(diagMessages(t, c.source, c.useLine), " | ")
			if !strings.Contains(got, c.want) {
				t.Errorf("messages on line %d = %q, want %q", c.useLine, got, c.want)
			}
		})
	}
}
